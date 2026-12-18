package via

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"sort"
	"strings"
)

type Server struct {
	appName  string
	commands []*Command
	errs     []error
	out      io.Writer
	errOut   io.Writer
	getenv   func(string) string
	flags    map[string]*Command
	strict   bool
}

// NewServer creates a new server.
// Builtin commands listed in names are added right away, so normal
// command duplication rules apply. Invalid app names are recorded and
// surface from Serve().
func NewServer(appName string, names ...BuiltinCommand) *Server {

	s := &Server{
		appName: strings.TrimSpace(appName),
		out:     os.Stdout,
		errOut:  os.Stderr,
		getenv:  os.Getenv,
	}

	if s.appName == "" {
		s.errs = append(s.errs, ErrAppNameEmpty)
	}

	for _, name := range names {
		if err := builtinCommand(name, s); err != nil {
			s.errs = append(s.errs, err)
		}
	}

	slog.Debug("via: server created", "app", s.appName)

	return s
}

// NewStrictServer creates a strict server — exact matching everywhere, with
// no prefix matching. Case-insensitive.
func NewStrictServer(appName string, names ...BuiltinCommand) *Server {

	s := NewServer(appName, names...)

	s.strict = true

	return s
}

// Cmd adds a command. Invalid verbs are recorded and surface from Serve();
// the command is not registered.
// Descriptions are set via Describe.
func (s *Server) Cmd(verb string, handler Handler) *Command {
	return s.addCommand(verb, handler, false)
}

// DefaultCmd adds a command as the default command. Invalid verbs are recorded
// and surface from Serve(); the command is not registered.
// Descriptions are set via Describe.
func (s *Server) DefaultCmd(verb string, handler Handler) *Command {
	return s.addCommand(verb, handler, true)
}

func (s *Server) addCommand(verb string, handler Handler, def bool) *Command {

	verb = strings.TrimSpace(verb)

	command := &Command{name: verb, handler: handler, isDefault: def, errs: make([]error, 0, 1)}

	switch verb {
	case "":
		s.errs = append(s.errs, ErrCommandVerbEmpty)
		return command
	default:
		for _, c := range s.commands {
			if strings.ToLower(c.name) == strings.ToLower(verb) {
				s.errs = append(s.errs, ErrCommandVerbDuplicate(verb))
				return command
			}
		}
	}

	s.commands = append(s.commands, command)

	return command
}

// Alias registers aliases for a command. Invalid verbs and aliases are
// recorded and surface from Serve().
func (s *Server) Alias(verb string, aliases ...string) *Server {

	verb = strings.TrimSpace(verb)

	if verb == "" {
		s.errs = append(s.errs, ErrCommandVerbEmpty)
		return s
	}

	command := s.commandByVerb(verb)

	if command == nil {
		s.errs = append(s.errs, ErrCommandVerbUnknown(verb))
		return s
	}

	for _, alias := range aliases {

		alias = strings.TrimSpace(alias)

		if alias == "" {
			s.errs = append(s.errs, ErrAliasEmpty())
			continue
		}

		duplicate := false

		lower := strings.ToLower(alias)

		for _, c := range s.commands {
			if strings.ToLower(c.name) == lower {
				duplicate = true
				break
			}
			if slices.ContainsFunc(c.aliases, func(a string) bool { return strings.ToLower(a) == lower }) {
				duplicate = true
				break
			}
		}

		if duplicate {
			s.errs = append(s.errs, ErrAliasDuplicate(alias))
			continue
		}

		command.aliases = append(command.aliases, alias)
	}

	return s
}

func (s *Server) commandByVerb(verb string) *Command {

	for _, c := range s.commands {
		if c.name == verb {
			return c
		}
	}

	return nil
}

// addGlobalFlag enables the entry-point flag for the command — the flag is
// the command name itself, dash-prefixed. Only built-ins registered through
// builtinCommand get flags.
func (s *Server) addGlobalFlag(command *Command) {

	if s.flags == nil {
		s.flags = make(map[string]*Command)
	}

	s.flags[strings.ToLower(command.name)] = command
}

func (s *Server) defaultCommand() *Command {
	for _, c := range s.commands {
		if c.isDefault {
			return c
		}
	}
	return nil
}

// suggestCommand finds the closest command verb to the token.
func (s *Server) suggestCommand(token string) string {

	verbs := make([]string, 0, len(s.commands))

	for _, c := range s.commands {
		verbs = append(verbs, c.name)
	}

	return matchSuggestion(token, verbs)
}

// matchCommand matches the command against the prefix.
// Matches command verbs and aliases. Exact > unique prefix match, case-insensitive.
// In strict mode, exact match only.
// Returns (command, nil) if matched, (nil, nil) if no match,
// or (nil, error) if ambiguous.
func (s *Server) matchCommand(prefix string) (*Command, error) {

	lower := strings.ToLower(prefix)

	// exact match on verb or alias wins
	for _, c := range s.commands {
		if strings.ToLower(c.name) == lower {
			return c, nil
		}
		for _, a := range c.aliases {
			if strings.ToLower(a) == lower {
				return c, nil
			}
		}
	}

	if s.strict {
		return nil, nil
	}

	// prefix match — collapse matches to distinct commands
	seen := make(map[*Command]bool, len(s.commands))

	for _, c := range s.commands {
		if strings.HasPrefix(strings.ToLower(c.name), lower) {
			seen[c] = true
		}
		for _, a := range c.aliases {
			if strings.HasPrefix(strings.ToLower(a), lower) {
				seen[c] = true
			}
		}
	}

	count := 0
	var matched *Command

	for c := range seen {
		count++
		matched = c
	}

	switch count {
	case 0:
		return nil, nil
	case 1:
		return matched, nil
	default:
		return nil, ErrMatchAmbiguous("command", prefix, s.ambiguousCandidates(prefix)...)
	}
}

// matchFlag matches the flag against the registered flags — exact > unique
// prefix match, case-insensitive. In strict mode, exact match only.
// Returns (command, nil) if matched, (nil, nil) if no match,
// or (nil, error) if ambiguous.
func (s *Server) matchFlag(name string) (*Command, error) {

	if strings.TrimSpace(name) == "" {
		return nil, nil
	}

	lower := strings.ToLower(name)

	if command, ok := s.flags[lower]; ok {
		return command, nil
	}

	if s.strict {
		return nil, nil
	}

	seen := make(map[*Command]bool, len(s.flags))

	for _, command := range s.flags {
		if strings.HasPrefix(strings.ToLower(command.name), lower) {
			seen[command] = true
		}
	}

	count := 0
	var matched *Command

	for command := range seen {
		count++
		matched = command
	}

	switch count {
	case 0:
		return nil, nil
	case 1:
		return matched, nil
	default:
		return nil, ErrMatchAmbiguous("command", name, s.ambiguousFlagCandidates(name)...)
	}
}

// ambiguousFlagCandidates returns the sorted distinct names of the commands
// whose flag is matched by prefix.
func (s *Server) ambiguousFlagCandidates(prefix string) []string {

	lower := strings.ToLower(prefix)

	seen := make(map[*Command]bool, len(s.flags))

	candidates := make([]string, 0, len(s.flags))

	for _, command := range s.flags {
		if strings.HasPrefix(strings.ToLower(command.name), lower) && !seen[command] {
			seen[command] = true

			candidates = append(candidates, command.name)
		}
	}

	sort.Strings(candidates)

	return candidates
}

// ambiguousCandidates returns the sorted distinct verbs of the commands whose
// names or aliases match the prefix.
func (s *Server) ambiguousCandidates(prefix string) []string {

	lower := strings.ToLower(prefix)

	seen := make(map[*Command]bool, len(s.commands))

	candidates := make([]string, 0, len(s.commands))

	for _, c := range s.commands {
		if strings.HasPrefix(strings.ToLower(c.name), lower) && !seen[c] {
			seen[c] = true

			candidates = append(candidates, c.name)
		}

		for _, alias := range c.aliases {
			if strings.HasPrefix(strings.ToLower(alias), lower) && !seen[c] {
				seen[c] = true

				candidates = append(candidates, c.name)
			}
		}
	}

	sort.Strings(candidates)

	return candidates
}

// matchParameter matches the parameter against the prefix.
// Exact > unique prefix match, case-insensitive.
// In strict mode, exact match only.
// Returns (parameter, nil) if matched, (nil, nil) if no match,
// or (nil, error) if ambiguous.
func (s *Server) matchParameter(command *Command, prefix string) (*parameter, error) {

	names := make([]string, 0, len(command.parameters))

	for _, p := range command.parameters {
		names = append(names, p.name)
	}

	name, err := s.uniquePrefix(names, prefix, "parameter")
	if err != nil {
		return nil, err
	}

	switch name {
	case "":
		return nil, nil
	default:
		return command.matchParameter(name), nil
	}
}

// validate collects semantic errors: multiple default commands and multiple
// default arguments.
func (s *Server) validate() []error {

	var errs []error
	var defaults []*Command

	// Check all names (verbs plus aliases) so registration order doesn't matter.
	seen := make(map[string]bool, len(s.commands)*2)

	for _, c := range s.commands {
		for _, name := range append([]string{c.name}, c.aliases...) {
			key := strings.ToLower(name)
			if seen[key] {
				if name == c.name {
					errs = append(errs, ErrCommandVerbDuplicate(name))
				} else {
					errs = append(errs, ErrAliasDuplicate(name))
				}
			}
			seen[key] = true
		}
	}

	for _, c := range s.commands {
		if c.isDefault {
			defaults = append(defaults, c)
		}
	}

	if len(defaults) > 1 {
		names := make([]string, 0, len(defaults))
		for _, c := range defaults {
			names = append(names, c.name)
		}
		errs = append(errs, ErrDefaultCommandsMultiple(names...))
	}

	for _, c := range s.commands {

		var defaultArguments []*parameter

		for _, p := range c.parameters {
			if p.isDefaultArgument() {
				defaultArguments = append(defaultArguments, p)
			}
		}

		if len(defaultArguments) > 1 {
			names := make([]string, 0, len(defaultArguments))

			for _, p := range defaultArguments {
				names = append(names, p.name)
			}

			errs = append(errs, ErrDefaultArgsMultiple(c.name, names...))
		}
	}

	return errs
}

// verify checks the server definitions and returns an error if any are invalid.
// It collects creation-time errors (empty app name, empty or duplicate verbs,
// empty or duplicate parameter names, invalid values, missing handlers) and semantic validation errors.
func (s *Server) verify() error {

	errs := make([]error, 0, len(s.errs))
	errs = append(errs, s.errs...)

	for _, c := range s.commands {
		if c.handler == nil {
			errs = append(errs, ErrCommandHandlerMissing(c.name))
		}
		errs = append(errs, c.errs...)
		for _, p := range c.parameters {
			errs = append(errs, p.errs...)
		}

		// Report parameters that read the same environment variable.
		seen := make(map[string]*parameter)

		for _, p := range c.parameters {
			if !p.supportsEnvValues() {
				continue
			}
			envKey := argEnv(s.appName, c.name, p.name)
			if prev, ok := seen[envKey]; ok {
				errs = append(errs, ErrEnvCollision(c.name, prev.name, p.name, envKey))
			} else {
				seen[envKey] = p
			}
		}

		// Apply deferred parameter descriptions — the parameter may have been
		// added after Describe. Sort the keys for deterministic error order.
		if len(c.pendingDescriptions) > 0 {
			keys := make([]string, 0, len(c.pendingDescriptions))
			for name := range c.pendingDescriptions {
				keys = append(keys, name)
			}
			sort.Strings(keys)

			for _, name := range keys {
				description := c.pendingDescriptions[name]
				if p := c.matchParameter(name); p != nil {
					p.description = description
					delete(c.pendingDescriptions, name)
					continue
				}
				errs = append(errs, ErrParameterUnknown(c.name, name))
			}
		}
	}

	errs = append(errs, s.validate()...)

	if len(errs) > 0 {
		err := errors.Join(errs...)
		slog.Debug("via: invalid definitions", "err", err)
		return err
	}

	slog.Debug("via: definitions valid", "commands", len(s.commands))

	return nil
}

// Serve parses args, builds the URL, and calls the command handler.
// Usage errors print the app help to stderr before returning the error.
// Returns a via error (exit 2) for parse and definition errors, or the handler error (exit 1).
func (s *Server) Serve(args []string) error {

	if err := s.verify(); err != nil {
		return newViaError(err)
	}

	p := newParser(s)
	req, err := p.parse(args)

	if err != nil {
		if errors.Is(err, ErrArgsMissing) || errors.Is(err, ErrCommandUnknown) {
			slog.Debug("via: usage", "err", err)

			for _, arg := range args {
				token := strings.TrimSpace(arg)
				if token == "" {
					continue
				}
				if suggestion := s.suggestCommand(token); suggestion != "" {
					if _, err := fmt.Fprintf(s.errOut, "Did you mean %q?\n\n", suggestion); err != nil {
						slog.Error("via: suggestion output failed", "err", err)
					}
				}
				break
			}

			if err := s.printAppHelp(s.errOut); err != nil {
				slog.Error("via: help output failed", "err", err)
			}
		} else {
			slog.Debug("via: parse failed", "err", err)
		}

		return newViaError(err)
	}

	command := s.commandByVerb(req.command)

	u := req.Url()

	slog.Debug("via: url built", "url", u.String())
	slog.Debug("via: executing", "command", command.name)

	if err := command.handler(u); err != nil {
		slog.Debug("via: handler failed", "command", command.name, "err", err)
		return err
	}

	return nil
}

// printHelp prints app help, or command help for the given command.
// It returns an error if the output cannot be written.
func (s *Server) printHelp(command *Command, w io.Writer) error {

	if command == nil {
		return s.printAppHelp(w)
	}

	return s.printCommandHelp(command, w)
}

func (s *Server) printAppHelp(w io.Writer) error {

	if _, err := fmt.Fprintf(w, "Usage: %s <command> [-arguments [values]]\n\n", s.appName); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(w, "Commands:"); err != nil {
		return err
	}

	for _, c := range s.commands {
		marker := ""
		if c.isDefault {
			marker = " (default)"
		}
		if _, err := fmt.Fprintf(w, "  %s%s\n", c.name, marker); err != nil {
			return err
		}
	}

	if help := s.commandByVerb("help"); help != nil && help.description != "" {
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
		for _, line := range strings.Split(help.description, "\n") {
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *Server) printCommandHelp(command *Command, w io.Writer) error {

	usageStr := fmt.Sprintf("Usage: %s %s", s.appName, command.name)

	if len(command.parameters) > 0 {
		usageStr += " [-arguments [values]]"
	}

	if _, err := fmt.Fprintln(w, usageStr+"\n"); err != nil {
		return err
	}

	if desc := command.description; len(desc) > 0 {
		for _, line := range strings.Split(desc, "\n") {
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}

	if len(command.parameters) == 0 {
		if _, err := fmt.Fprintln(w, "Command has no arguments."); err != nil {
			return err
		}
		return nil
	}

	if _, err := fmt.Fprintln(w, "Arguments:"); err != nil {
		return err
	}

	for _, p := range command.parameters {

		markers := make([]string, 0, 8)

		if p.isFlag() {
			markers = append(markers, "flag")
		}

		if p.allowsMultipleValues() {
			markers = append(markers, "supports multiple values")
		}

		if p.supportsEnvValues() {
			markers = append(markers, "env "+argEnv(s.appName, command.name, p.name))
		}

		if p.hasOption(OptInt) {
			markers = append(markers, "numbers-only")
		}

		if p.allowsDashedValues() {
			markers = append(markers, "allows -values")
		}

		if p.isRequired() {
			markers = append(markers, "required")
		}

		if p.isExclusive() {
			markers = append(markers, "exclusive")
		}

		if p.isDefaultArgument() {
			markers = append(markers, "default argument")
		}

		line := p.name

		if len(markers) > 0 {
			line += " (" + strings.Join(markers, ", ") + ")"
		}

		if len(p.values) > 0 {
			values := make([]string, 0, len(p.values))

			for i, v := range p.values {
				if p.isFirstValueDefault() && i == 0 {
					v += " (default)"
				}
				values = append(values, v)
			}

			line += ", values: " + strings.Join(values, ", ")
		}

		if _, err := fmt.Fprintf(w, "  %s\n", line); err != nil {
			return err
		}

		if p.description != "" {
			for _, line := range strings.Split(p.description, "\n") {
				if _, err := fmt.Fprintln(w, "    "+line); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
