package via

import (
	"fmt"
	"net/url"
)

// BuiltinCommand is a built-in command.
type BuiltinCommand int

const (
	// BuiltinHelp prints usage and the command list.
	BuiltinHelp BuiltinCommand = iota + 1
	// BuiltinVersion prints the app name, version, and vcs revision.
	BuiltinVersion
)

func helpHandler(server *Server) Handler {
	return func(u *url.URL) error {
		if cmdName := u.Query().Get("command"); cmdName != "" {
			cmd, err := server.matchCommand(cmdName)
			if err != nil {
				return err
			}
			if cmd == nil {
				return ErrCommandVerbUnknown(cmdName)
			}
			server.printHelp(cmd)
			return nil
		}
		server.printHelp(nil)
		return nil
	}
}

func versionHandler(server *Server) Handler {
	return func(u *url.URL) error {
		fmt.Println(versionLine(server.appName))
		return nil
	}
}

func helpDescription(server *Server) []string {
	return []string{
		fmt.Sprintf("Run '%s help <command>' to learn more about a command.", server.appName),
	}
}

var versionDescription = []string{
	"Print the application version.",
}

// builtinCommand creates a built-in command.
// The help command's "command" parameter takes any input and validates at
// runtime, so built-ins are created during server construction.
func builtinCommand(name BuiltinCommand, server *Server) error {
	switch name {
	case BuiltinHelp:
		cmd := server.Cmd("help", helpHandler(server), helpDescription(server)...)
		cmd.Param("command", OptDefaultArg)
		return nil
	case BuiltinVersion:
		server.Cmd("version", versionHandler(server), versionDescription...)
		return nil
	default:
		return ErrBuiltinUnknown
	}
}
