package via

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func noopHandler(u *url.URL) error { return nil }

func TestBuiltinAddsHelp(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.verify()

	equalValues(t, s.commandByVerb("help").name, "help")
}

func TestBuiltinRejectsDuplicateVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("help", nil)

	err := s.verify()

	hasError(t, err, true)
}

func TestBuiltinRejectsUnknownName(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinCommand(99))

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrBuiltinUnknown), true)
}

func TestHelpCommandPrintsUsageAndCommands(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("backup", noopHandler)

	s.Cmd("cleanup", noopHandler)

	err := s.Serve([]string{"help"})

	hasError(t, err, false)
}

func TestHelpCommandPrintsCommandHelp(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	c := s.Cmd("cleanup", noopHandler)

	c.Param("id", OptDefaultArg, OptMultiple)

	err := s.Serve([]string{"help", "cleanup"})

	hasError(t, err, false)
}

func TestBuiltinAddsVersion(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinVersion)

	s.verify()

	equalValues(t, s.commandByVerb("version").name, "version")
}

func TestVersionCommandPrintsAppNameAndVersion(t *testing.T) {

	old := Version

	Version = "v1.4.2"

	defer func() { Version = old }()

	s := NewServer("myapp", BuiltinVersion)

	var out strings.Builder
	s.out = &out
	s.Serve([]string{"version"})

	equalValues(t, strings.Contains(out.String(), "myapp"), true)

	equalValues(t, strings.Contains(out.String(), "v1.4.2"), true)
}

func TestVersionCommandPrintsWithoutVersion(t *testing.T) {

	old := Version

	Version = ""

	defer func() { Version = old }()

	s := NewServer("myapp", BuiltinVersion)

	var out strings.Builder
	s.out = &out
	s.Serve([]string{"version"})

	equalValues(t, strings.Contains(out.String(), "myapp"), true)
}

func TestHelpCommandListsBuiltins(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp, BuiltinVersion)

	var out strings.Builder
	s.out = &out
	s.Serve([]string{"help", "version"})

	equalValues(t, strings.Contains(out.String(), "version"), true)
}

func TestHelpCommandReturnsErrorOnWriteFailure(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.out = failingWriter{}

	err := s.Serve([]string{"help"})

	hasError(t, err, true)
}

func TestVersionCommandReturnsErrorOnWriteFailure(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinVersion)

	s.out = failingWriter{}

	err := s.Serve([]string{"version"})

	hasError(t, err, true)
}

func TestHelpCommandHasDescription(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.verify()

	help := s.commandByVerb("help")

	equalValues(t, strings.Contains(help.description, helpDescription), true)
}

func TestHelpCommandRejectsUnknownCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("cleanup", noopHandler)

	err := s.Serve([]string{"help", "unknown-command"})

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "unknown command"), true)

	equalValues(t, ExitCode(err), 2)
}

func TestHelpHandlerWithAmbiguousArgument(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("backup", noopHandler)

	s.Cmd("backup-all", noopHandler)

	err := s.Serve([]string{"help", "back"})

	hasError(t, err, true)

	equalValues(t, ExitCode(err), 2)
}

func TestVersionLineWithVersionSet(t *testing.T) {

	old := Version

	Version = "v1.4.2"

	defer func() { Version = old }()

	line := versionLine("myapp")

	equalValues(t, strings.Contains(line, "myapp"), true)

	equalValues(t, strings.Contains(line, "v1.4.2"), true)
}

func TestVersionLineWithRevisionPresent(t *testing.T) {

	old := Version

	Version = "v1.4.2"

	defer func() { Version = old }()

	if rev := vcsRevision(); rev == "" {
		t.Skip("no revision in this build")
	} else {
		line := versionLine("myapp")

		equalValues(t, strings.Contains(line, "("+rev+")"), true)
	}
}

func TestVersionLineWithoutVersion(t *testing.T) {

	old := Version

	Version = ""

	defer func() { Version = old }()

	line := versionLine("myapp")

	equalValues(t, strings.Contains(line, "myapp"), true)

	equalValues(t, strings.Contains(line, "v1.4.2"), false)
}
