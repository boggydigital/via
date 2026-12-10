package via

import (
	"net/url"
)

// BuiltinCommand is a built-in command.
type BuiltinCommand int

const (
	// BuiltinHelp prints usage and the command list.
	BuiltinHelp BuiltinCommand = iota + 1
)

// builtinCommand creates a Command for a built-in.
// The help command captures the registered verbs as its parameter values,
// so it must be created after the commands are registered.
func builtinCommand(name BuiltinCommand, server *Server) (*Command, error) {
	switch name {
	case BuiltinHelp:
		cmd := &Command{
			name: "help",
			handler: func(u *url.URL) error {
				var cmd *Command
				if cmdName := u.Query().Get("command"); cmdName != "" {
					cmd = server.commandByVerb(cmdName)
				}
				server.printHelp(cmd)
				return nil
			},
			errs: make([]error, 0, 1),
		}
		verbs := make([]string, 0, len(server.commands))
		for _, c := range server.commands {
			verbs = append(verbs, c.name)
		}
		cmd.Param("command", OptDefaultArg, verbs...)
		return cmd, nil
	}
	return nil, ErrBuiltinUnknown
}
