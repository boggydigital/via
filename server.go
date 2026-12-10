package via

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

type Server struct {
	appName         string
	commands        []*Command
	descriptions    map[string][]string
	errs            []error
	pendingBuiltins []BuiltinCommand
}

// NewServer creates a new server.
// Builtin commands listed in names are added when the server is first used
// (Serve), so the help command's values see all commands registered
// by then. Invalid app names are recorded and surface from Serve().
func NewServer(appName string, names ...BuiltinCommand) *Server {
	s := &Server{appName: strings.TrimSpace(appName), descriptions: make(map[string][]string)}
	if s.appName == "" {
		s.errs = append(s.errs, ErrAppNameEmpty)
	}
	s.pendingBuiltins = append(s.pendingBuiltins, names...)
	slog.Info("via: server created", "app", s.appName)
	return s
}

// Cmd adds a command. Invalid verbs are recorded and surface from Serve().
func (s *Server) Cmd(verb string, handler Handler, descriptions ...string) *Command {
	return s.addCommand(verb, handler, false, descriptions...)
}

// DefaultCmd adds a command as the default command. Invalid verbs are recorded and surface from Serve().
func (s *Server) DefaultCmd(verb string, handler Handler, descriptions ...string) *Command {
	return s.addCommand(verb, handler, true, descriptions...)
}

func (s *Server) addCommand(verb string, handler Handler, def bool, descriptions ...string) *Command {
	verb = strings.TrimSpace(verb)
	command := &Command{name: verb, handler: handler, isDefault: def, errs: make([]error, 0, 1)}
	if verb == "" {
		s.errs = append(s.errs, ErrCommandVerbEmpty)
	} else {
		for _, c := range s.commands {
			if c.name == verb {
				s.errs = append(s.errs, ErrCommandVerbDuplicate(verb))
				break
			}
		}
		if len(descriptions) > 0 {
			s.descriptions[verb] = descriptions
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
		for _, c := range s.commands {
			if c.name == alias {
				duplicate = true
				break
			}
			for _, a := range c.aliases {
				if a == alias {
					duplicate = true
					break
				}
			}
			if duplicate {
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

// ensureBuiltins adds the builtin commands listed in NewServer.
// It is called before the server is used, so the help command's values see
// all commands registered by then.
func (s *Server) ensureBuiltins() {
	if len(s.pendingBuiltins) == 0 {
		return
	}
	names := s.pendingBuiltins
	s.pendingBuiltins = nil
	s.addBuiltins(names...)
	slog.Info("via: builtins added", "count", len(names))
}

// addBuiltins adds built-in commands. Invalid built-ins are recorded and surface from Serve().
func (s *Server) addBuiltins(names ...BuiltinCommand) {
	for _, name := range names {
		command, err := builtinCommand(name, s)
		if err != nil {
			s.errs = append(s.errs, err)
			continue
		}
		duplicate := false
		for _, c := range s.commands {
			if c.name == command.name {
				duplicate = true
				break
			}
		}
		if duplicate {
			s.errs = append(s.errs, ErrCommandVerbDuplicate(command.name))
			continue
		}
		s.commands = append(s.commands, command)
	}
}

func (s *Server) commandByVerb(verb string) *Command {
	for _, c := range s.commands {
		if c.name == verb {
			return c
		}
	}
	return nil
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
// Returns (command, nil) if matched, (nil, nil) if no match,
// or (nil, error) if ambiguous.
func (s *Server) matchCommand(prefix string) (*Command, error) {
	names := make([]string, 0, len(s.commands))
	nameToCmd := make(map[string]*Command, len(s.commands))
	for _, c := range s.commands {
		names = append(names, c.name)
		nameToCmd[c.name] = c
		for _, a := range c.aliases {
			names = append(names, a)
			nameToCmd[a] = c
		}
	}
	name, err := uniquePrefix(names, prefix, "command")
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, nil
	}
	return nameToCmd[name], nil
}

// matchParameter matches the parameter against the prefix.
// Exact > unique prefix match, case-insensitive.
// Returns (parameter, nil) if matched, (nil, nil) if no match,
// or (nil, error) if ambiguous.
func (s *Server) matchParameter(command *Command, prefix string) (*parameter, error) {
	names := make([]string, 0, len(command.parameters))
	for _, p := range command.parameters {
		names = append(names, p.name)
	}
	name, err := uniquePrefix(names, prefix, "parameter")
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, nil
	}
	return command.matchParameter(name), nil
}

// validate collects semantic errors: multiple default commands, multiple
// default arguments, a default argument that is a flag, a flag with values,
// and FirstValueIsDefault with no values.
func (s *Server) validate() []error {
	var errs []error
	var defaults []*Command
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
		for _, p := range c.parameters {
			if p.isDefaultArgument() && p.isFlag() {
				errs = append(errs, ErrDefaultArgCannotBeFlag(c.name, p.name))
			}
			if p.isFlag() && len(p.values) > 0 {
				errs = append(errs, ErrFlagVal(c.name, p.name))
			}
			if p.isFirstValueDefault() && len(p.values) == 0 {
				errs = append(errs, ErrFirstValIsDefaultRequiresVals(c.name, p.name))
			}
		}
	}
	return errs
}

// verify checks the server definitions and returns an error if any are invalid.
// It collects creation-time errors (empty app name, empty or duplicate verbs,
// empty or duplicate parameter names, invalid values) and semantic validation errors.
func (s *Server) verify() error {
	s.ensureBuiltins()
	errs := make([]error, 0, len(s.errs))
	errs = append(errs, s.errs...)
	for _, c := range s.commands {
		errs = append(errs, c.errs...)
		for _, p := range c.parameters {
			errs = append(errs, p.errs...)
		}
	}
	errs = append(errs, s.validate()...)
	if len(errs) > 0 {
		err := errors.Join(errs...)
		slog.Error("via: invalid definitions", "err", err)
		return err
	}
	slog.Debug("via: definitions valid", "commands", len(s.commands))
	return nil
}

// Serve parses args, builds the URL, and calls the command handler.
// Usage errors (no command specified, unknown command) print the app help
// before returning the error.
func (s *Server) Serve(args []string) error {
	if err := s.verify(); err != nil {
		return err
	}
	p := newParser(s)
	req, err := p.parse(args)
	if err != nil {
		if errors.Is(err, ErrArgsMissing) || errors.Is(err, ErrCommandUnknown) {
			slog.Warn("via: usage", "err", err)
			for _, arg := range args {
				token := strings.TrimSpace(arg)
				if token == "" {
					continue
				}
				if suggestion := s.suggestCommand(token); suggestion != "" {
					fmt.Printf("Did you mean %q?\n\n", suggestion)
				}
				break
			}
			s.printAppHelp()
		} else {
			slog.Error("via: parse failed", "err", err)
		}
		return err
	}
	command := s.commandByVerb(req.command)
	if command == nil {
		s.printAppHelp()
		return ErrCommandUnknown
	}
	if command.handler == nil {
		return ErrCommandHandlerMissing(req.command)
	}
	u := req.Url()
	slog.Debug("via: url built", "url", u.String())
	slog.Info("via: executing", "command", command.name)
	if err := command.handler(u); err != nil {
		slog.Error("via: handler failed", "command", command.name, "err", err)
		return err
	}
	return nil
}

// printHelp prints app help, or command help for the given command.
func (s *Server) printHelp(command *Command) {
	if command == nil {
		s.printAppHelp()
		return
	}
	s.printCommandHelp(command)
}

func (s *Server) printAppHelp() {
	fmt.Printf("Usage: %s <command> [-arguments [values]]\n\n", s.appName)
	fmt.Println("Commands:")
	for _, c := range s.commands {
		marker := ""
		if c.isDefault {
			marker = " (default)"
		}
		fmt.Printf("  %s%s\n", c.name, marker)
	}
}

func (s *Server) printCommandHelp(command *Command) {
	usageStr := fmt.Sprintf("Usage: %s %s", s.appName, command.name)

	if len(command.parameters) > 0 {
		usageStr += fmt.Sprint(" [-arguments [values]]")
	}
	fmt.Println(usageStr)

	if desc := s.descriptions[command.name]; len(desc) > 0 {
		fmt.Println()
		for _, line := range desc {
			fmt.Println(line)
		}
		fmt.Println()
	}

	if len(command.parameters) == 0 {
		fmt.Println("Command has no arguments.")
		return
	}

	fmt.Println("Arguments:")
	for _, p := range command.parameters {
		markers := make([]string, 0, 6)
		if p.isFlag() {
			markers = append(markers, "flag")
		}
		if p.allowsMultipleValues() {
			markers = append(markers, "supports multiple values")
		}
		if p.supportsEnvValues() {
			markers = append(markers, "env")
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
		fmt.Printf("  %s\n", line)
	}
}
