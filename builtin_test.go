package via

import (
	"net/url"
	"strings"
	"testing"

	"github.com/boggydigital/testo"
)

func noopHandler(u *url.URL) error { return nil }

func TestBuiltinAddsHelp(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp)

	s.verify()

	testo.EqualValues(t, s.commandByVerb("help").name, "help")
}

func TestBuiltinRejectsDuplicateVerb(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("help", nil)

	err := s.verify()

	testo.Error(t, err, true)
}

func TestBuiltinRejectsUnknownName(t *testing.T) {

	s := NewServer("myapp", BuiltinCommand(99))

	err := s.verify()

	testo.Error(t, err, true)
}

func TestHelpCommandPrintsUsageAndCommands(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("backup", noopHandler)

	s.Cmd("cleanup", noopHandler)

	err := s.Serve([]string{"help"})

	testo.Error(t, err, false)
}

func TestHelpCommandPrintsCommandHelp(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp)

	c := s.Cmd("cleanup", noopHandler)

	c.Param("id", OptDefaultArg|OptMultiple)

	err := s.Serve([]string{"help", "cleanup"})

	testo.Error(t, err, false)
}

func TestBuiltinAddsVersion(t *testing.T) {

	s := NewServer("myapp", BuiltinVersion)

	s.verify()

	testo.EqualValues(t, s.commandByVerb("version").name, "version")
}

func TestVersionCommandPrintsAppNameAndVersion(t *testing.T) {

	old := Version

	Version = "v1.4.2"

	defer func() { Version = old }()

	s := NewServer("myapp", BuiltinVersion)

	var out strings.Builder
	s.out = &out
	s.Serve([]string{"version"})

	testo.EqualValues(t, strings.Contains(out.String(), "myapp"), true)

	testo.EqualValues(t, strings.Contains(out.String(), "v1.4.2"), true)
}

func TestVersionCommandPrintsWithoutVersion(t *testing.T) {

	old := Version

	Version = ""

	defer func() { Version = old }()

	s := NewServer("myapp", BuiltinVersion)

	var out strings.Builder
	s.out = &out
	s.Serve([]string{"version"})

	testo.EqualValues(t, strings.Contains(out.String(), "myapp"), true)
}

func TestHelpCommandListsBuiltins(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp, BuiltinVersion)

	var out strings.Builder
	s.out = &out
	s.Serve([]string{"help", "version"})

	testo.EqualValues(t, strings.Contains(out.String(), "version"), true)
}

func TestHelpCommandReturnsErrorOnWriteFailure(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp)

	s.out = failingWriter{}

	err := s.Serve([]string{"help"})

	testo.Error(t, err, true)
}

func TestVersionCommandReturnsErrorOnWriteFailure(t *testing.T) {

	s := NewServer("myapp", BuiltinVersion)

	s.out = failingWriter{}

	err := s.Serve([]string{"version"})

	testo.Error(t, err, true)
}

func TestHelpCommandHasDescription(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp)

	s.verify()

	desc := strings.Join(s.descriptions["help"], "\n")

	testo.EqualValues(t, strings.Contains(desc, helpDescription), true)
}

func TestHelpCommandRejectsUnknownCommand(t *testing.T) {

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("cleanup", noopHandler)

	err := s.Serve([]string{"help", "unknown-command"})

	testo.Error(t, err, true)

	testo.EqualValues(t, strings.Contains(err.Error(), "unknown command"), true)
}
