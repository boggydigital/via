package via

import (
	"log/slog"
	"net/url"
	"strings"
)

// request is the parsed request — command, arguments.
// arguments is the single source of truth: flags are stored as empty slices,
// values as one-or-more entries.
type request struct {
	command   string
	arguments map[string][]string
}

// Url builds the cli:// URL for the request.
// Scheme cli, host via, path = command, query = arguments.
// Flags and empty values are encoded as "true".
// Multiple values repeat the key.
// Query keys are sorted for deterministic output.
func (r *request) Url() *url.URL {

	u := &url.URL{
		Scheme: "cli",
		Host:   "via",
		Path:   r.command,
	}

	q := u.Query()

	for name, values := range r.arguments {
		if len(values) == 0 {
			q.Set(name, "true")
			continue
		}
		for _, value := range values {
			q.Add(name, value)
		}
	}

	u.RawQuery = q.Encode()

	return u
}

type parser struct {
	server  *Server
	request *request
	command *Command
	active  *parameter
	named   *parameter
	pending bool
}

func newParser(server *Server) *parser {
	return &parser{
		server: server,
		request: &request{
			arguments: make(map[string][]string),
		},
	}
}

// parse parses raw args into a request.
// Order matters: user-provided values are parsed first, env fills in what
// the user didn't provide, FirstValueIsDefault fills last, and validation
// runs last so it sees the final request.
func (p *parser) parse(args []string) (*request, error) {

	tokens := make([]string, 0, len(args))
	tokens = append(tokens, args...)

	if len(tokens) == 0 || strings.TrimSpace(tokens[0]) == "" {
		return nil, ErrArgsMissing
	}

	consumed, err := p.parseCommand(tokens[0])
	if err != nil {
		return nil, err
	}

	start := 0
	if consumed {
		start = 1
	}

	for _, token := range tokens[start:] {
		if err := p.step(token); err != nil {
			return nil, err
		}
	}

	if p.pending {
		return nil, ErrValMissing(p.named.name)
	}

	if err := readEnvArgs(p.server, p.request); err != nil {
		return nil, err
	}

	p.fillDefaults()

	if err := p.validate(); err != nil {
		return nil, err
	}

	return p.request, nil
}

// parseCommand resolves the command from the first token.
// The entry-point flag "-<command>" invokes a built-in command — the flag
// is the command name itself, dash-prefixed.
// Returns (true, nil) if the token was consumed as a command,
// (false, nil) if the default command was used,
// or (false, error) if the token is unknown.
func (p *parser) parseCommand(token string) (bool, error) {

	if strings.HasPrefix(token, "-") {

		name := strings.TrimLeft(token, "-")

		command, err := p.server.matchFlag(name)
		if err != nil {
			return false, err
		}

		if command != nil {
			p.command = command
			p.request.command = command.name

			slog.Debug("via: command", "verb", command.name, "default", false)

			return true, nil
		}
	}

	var command *Command
	var consumed bool

	command, err := p.server.matchCommand(token)
	if err != nil {
		return false, err
	}

	switch command {
	case nil:
		command = p.server.defaultCommand()
		if command == nil {
			return false, ErrCommandUnknown
		}
	default:
		consumed = true
	}

	p.command = command
	p.request.command = command.name

	slog.Debug("via: command", "verb", command.name, "default", !consumed)

	return consumed, nil
}

// step processes a single token.
// Dashed tokens go to the matching parameter; bare tokens go to the default
// argument (or error if there is none). A dashed token that matches no
// parameter is consumed as a value only when the active parameter accepts
// dash-prefixed values (fixed set or OptDashVal); otherwise it is an error.
// The "-key=value" form is supported: the token is split on the first "="
// and the value is consumed in the same token.
func (p *parser) step(token string) error {

	if strings.HasPrefix(token, "-") {

		// "-key=value" form — split the token on the first "=".
		if before, after, found := strings.Cut(token, "="); found {

			name := strings.TrimLeft(before, "-")

			if strings.TrimSpace(name) == "" {
				return ErrTokenUnknown(token)
			}

			parameter, err := p.server.matchParameter(p.command, name)
			if err != nil {
				return err
			}

			if parameter != nil {
				if p.pending {
					return ErrValMissing(p.named.name)
				}

				if parameter.isFlag() {
					return ErrFlagTakesNoVals(parameter.name)
				}

				p.active = parameter
				p.named = parameter

				return p.consumeValue(parameter, after)
			}
			// The name matches no parameter — fall through to the dashed-value path.
		}

		name := strings.TrimLeft(token, "-")
		if strings.TrimSpace(name) == "" {
			return ErrTokenUnknown(token)
		}

		parameter, err := p.server.matchParameter(p.command, name)
		if err != nil {
			return err
		}

		if parameter != nil {
			if p.pending {
				return ErrValMissing(p.named.name)
			}

			if parameter.isFlag() {
				p.active = nil

				if _, ok := p.request.arguments[parameter.name]; !ok {
					p.request.arguments[parameter.name] = []string{}
				}
				return nil
			}

			p.active = parameter
			p.named = parameter
			p.pending = true

			return nil
		}
		active, err := p.activeParameter(token)
		if err != nil {
			return err
		}

		if len(active.values) == 0 && !active.allowsDashedValues() {
			return ErrTokenUnknown(token)
		}

		return p.consumeValue(active, token)
	}

	// value path
	active, err := p.activeParameter(token)
	if err != nil {
		return err
	}

	return p.consumeValue(active, token)
}

// activeParameter returns the active parameter, or the default argument when
// no parameter is active. Returns ErrTokenUnknown when there is neither.
func (p *parser) activeParameter(token string) (*parameter, error) {

	if p.active != nil {
		return p.active, nil
	}

	for _, param := range p.command.parameters {
		if param.isDefaultArgument() {
			p.active = param
			return param, nil
		}
	}

	return nil, ErrTokenUnknown(token)
}

// consumeValue consumes a value for the active parameter.
// Fixed-value parameters are validated against their values and the raw
// token is replaced with the canonical value.
func (p *parser) consumeValue(active *parameter, raw string) error {

	if strings.TrimSpace(raw) == "" {
		return ErrValEmpty
	}

	if len(active.values) > 0 {
		name, err := p.server.uniquePrefix(active.values, raw, "value")
		if err != nil {
			return err
		}

		if name == "" {
			return ErrValInvalid(raw, active.name)
		}

		raw = name
	}

	value, err := active.validateIntConstraint(raw)
	if err != nil {
		return ErrValInvalid(value, active.name)
	}

	p.request.arguments[active.name] = append(p.request.arguments[active.name], value)

	p.pending = false

	return nil
}

// fillDefaults applies the first value as the default for parameters
// that have no values (user provided nothing and env didn't provide).
func (p *parser) fillDefaults() {

	for _, param := range p.command.parameters {

		if len(p.request.arguments[param.name]) > 0 {
			continue
		}

		if defaultValue, ok := param.defaultValue(); ok {
			value, _ := param.validateIntConstraint(defaultValue)
			p.request.arguments[param.name] = append(p.request.arguments[param.name], value)
			slog.Debug("via: default applied", "param", param.name, "value", value)
		}
	}
}

// validate checks required arguments, multiple values, and exclusivity.
func (p *parser) validate() error {

	for _, param := range p.command.parameters {
		if !param.isRequired() {
			continue
		}
		if param.isFlag() {
			if _, ok := p.request.arguments[param.name]; !ok {
				return ErrRequiredFlagMissing(param.name)
			}
		} else {
			if len(p.request.arguments[param.name]) == 0 {
				return ErrRequiredArgMissing(param.name)
			}
		}
	}

	for _, param := range p.command.parameters {
		if !param.allowsMultipleValues() && len(p.request.arguments[param.name]) > 1 {
			return ErrParameterSingleVal(param.name)
		}
	}

	var exclusive []*parameter

	for _, param := range p.command.parameters {
		if param.isExclusive() {
			exclusive = append(exclusive, param)
		}
	}

	var present []*parameter

	for _, param := range exclusive {
		if _, ok := p.request.arguments[param.name]; ok {
			present = append(present, param)
		}
	}

	if len(present) > 1 {
		names := make([]string, 0, len(present))
		for _, param := range present {
			names = append(names, param.name)
		}
		return ErrArgsExclusive(names...)
	}

	return nil
}
