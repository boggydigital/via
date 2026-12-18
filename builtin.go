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

const (
	helpDescription    = "Use help '<command>' to learn more about a command."
	versionDescription = "Print the application version."
)

func (s *Server) helpHandler(u *url.URL) error {

	var cmd *Command
	var err error

	if cmdName := u.Query().Get("command"); cmdName != "" {

		cmd, err = s.matchCommand(cmdName)
		if err != nil {
			return newViaError(err)
		}

		if cmd == nil {
			return newViaError(ErrCommandVerbUnknown(cmdName))
		}
	}

	return s.printHelp(cmd, s.out)
}

func (s *Server) versionHandler(_ *url.URL) error {

	if _, err := fmt.Fprintln(s.out, versionLine(s.appName)); err != nil {
		return err
	}

	return nil
}

// builtinCommand creates a built-in command.
// The help command's "command" parameter takes any input and validates at
// runtime, so built-ins are created during server construction.
func builtinCommand(name BuiltinCommand, server *Server) error {
	switch name {
	case BuiltinHelp:
		cmd := server.Cmd("help", server.helpHandler)
		cmd.Param("command", OptDefaultArg).
			Describe(helpDescription, nil)
		server.addGlobalFlag(cmd)
		return nil
	case BuiltinVersion:
		cmd := server.Cmd("version", server.versionHandler).
			Describe(versionDescription, nil)
		server.addGlobalFlag(cmd)
		return nil
	default:
		return ErrBuiltinUnknown
	}
}
