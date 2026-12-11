package via

import (
	"io"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/boggydigital/testo"
)

// captureStdout runs f with os.Stdout redirected to a pipe and returns the output.
func captureStdout(t *testing.T, f func()) string {

	t.Helper()

	old := os.Stdout

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	os.Stdout = w

	defer func() { os.Stdout = old }()

	f()

	w.Close()

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	return string(out)
}

func TestCmdAddsCommand(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	testo.EqualValues(t, c.name, "cleanup")

	testo.EqualValues(t, len(s.commands), 1)
}

func TestCmdRejectsEmptyVerb(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("", nil)

	err := s.verify()

	testo.Error(t, err, true)
}

func TestCmdRejectsDuplicateVerb(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("cleanup", nil)

	err := s.verify()

	testo.Error(t, err, true)
}

func TestCmdDoesNotAppendEmptyVerb(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("", nil)

	testo.EqualValues(t, len(s.commands), 0)
}

func TestCmdDoesNotAppendDuplicateVerb(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("cleanup", nil)

	testo.EqualValues(t, len(s.commands), 1)
}

func TestCmdStripsVerb(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("  cleanup  ", nil)

	testo.EqualValues(t, c.name, "cleanup")
}

func TestAliasAddsAliases(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list", "ls")

	testo.DeepEqual(t, c.aliases, []string{"list", "ls"})
}

func TestAliasStripsAliases(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	s.Alias("cleanup", "  list  ")

	testo.DeepEqual(t, c.aliases, []string{"list"})
}

func TestAliasRejectsUnknownVerb(t *testing.T) {

	s := NewServer("myapp")

	s.Alias("bogus", "list")

	err := s.verify()

	testo.Error(t, err, true)
}

func TestAliasRejectsEmptyVerb(t *testing.T) {

	s := NewServer("myapp")

	s.Alias("", "list")

	err := s.verify()

	testo.Error(t, err, true)
}

func TestAliasRejectsEmptyAlias(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "")

	err := s.verify()

	testo.Error(t, err, true)
}

func TestAliasRejectsDuplicateAlias(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	s.Alias("cleanup", "list")

	err := s.verify()

	testo.Error(t, err, true)
}

func TestAliasRejectsAliasCollidingWithVerb(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("list", nil)

	s.Alias("cleanup", "list")

	err := s.verify()

	testo.Error(t, err, true)
}

func TestAliasRejectsAliasCollidingWithOtherAlias(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("list", nil)

	s.Alias("cleanup", "ls")

	s.Alias("list", "ls")

	err := s.verify()

	testo.Error(t, err, true)
}

func TestCmdStoresHandler(t *testing.T) {

	s := NewServer("myapp")

	var handler Handler = func(u *url.URL) error { return nil }

	c := s.Cmd("cleanup", handler)

	testo.EqualValues(t, c.handler != nil, true)
}

func TestDefaultCmd(t *testing.T) {

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil)

	testo.EqualValues(t, c.isDefault, true)
}

func TestCmdIsNotDefault(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	testo.EqualValues(t, c.isDefault, false)
}

func TestDefaultCommand(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	testo.EqualValues(t, s.defaultCommand().name, "cleanup")
}

func TestDefaultCommandNoneWhenNoDefault(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	testo.Nil(t, s.defaultCommand(), true)
}

func TestMatchCommandExact(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("cleanup", nil)

	c, err := s.matchCommand("backup")

	testo.Error(t, err, false)

	testo.EqualValues(t, c.name, "backup")
}

func TestMatchCommandUnique(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("cleanup", nil)

	c, err := s.matchCommand("b")

	testo.Error(t, err, false)

	testo.EqualValues(t, c.name, "backup")
}

func TestMatchCommandNoMatch(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	c, err := s.matchCommand("xyz")

	testo.Error(t, err, false)

	testo.Nil(t, c, true)
}

func TestMatchCommandAmbiguous(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("backup-all", nil)

	c, err := s.matchCommand("bac")

	testo.Nil(t, c, true)

	testo.Error(t, err, true)
}

func TestMatchCommandAmbiguousDedupesByCommand(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("backup-all", nil)

	s.Alias("backup", "bck")

	_, err := s.matchCommand("b")

	testo.Error(t, err, true)

	testo.EqualValues(t, strings.Contains(err.Error(), "backup"), true)

	testo.EqualValues(t, strings.Contains(err.Error(), "backup-all"), true)

	testo.EqualValues(t, strings.Contains(err.Error(), "bck"), false)
}

func TestMatchParameterExact(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", 0)

	c.Param("slug", 0)

	p, err := s.matchParameter(c, "id")

	testo.Error(t, err, false)

	testo.EqualValues(t, p.name, "id")
}

func TestMatchParameterUnique(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", 0)

	c.Param("slug", 0)

	p, err := s.matchParameter(c, "s")

	testo.Error(t, err, false)

	testo.EqualValues(t, p.name, "slug")
}

func TestMatchParameterAmbiguous(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", 0)

	c.Param("id-all", 0)

	p, err := s.matchParameter(c, "i")

	testo.Nil(t, p, true)

	testo.Error(t, err, true)
}

func TestValidateValidServerHasNoErrors(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg|OptMultiple)

	c.Param("os", OptMultiple|OptEnv, "Windows", "macOS", "Linux")

	testo.EqualValues(t, len(s.validate()), 0)
}

func TestValidateMultipleDefaultCommandsIsAnError(t *testing.T) {

	s := NewServer("myapp")

	s.DefaultCmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	errs := s.validate()

	testo.EqualValues(t, len(errs), 1)
}

func TestValidateMultipleDefaultArgumentsIsAnError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg)

	c.Param("slug", OptDefaultArg)

	errs := s.validate()

	testo.EqualValues(t, len(errs), 1)
}

func TestValidateDefaultArgumentCannotBeAFlag(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg|OptFlag)

	errs := s.validate()

	testo.EqualValues(t, len(errs), 1)
}

func TestValidateFirstValueIsDefaultRequiresValues(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptFirstValDefault)

	errs := s.validate()

	testo.EqualValues(t, len(errs), 1)
}

func TestValidateFirstValueIsDefaultWithValuesIsValid(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptFirstValDefault, "Windows", "macOS")

	testo.EqualValues(t, len(s.validate()), 0)
}

func TestValidateRequiredFirstValueIsDefaultIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptRequired|OptFirstValDefault, "Windows", "macOS")

	errs := s.validate()

	testo.EqualValues(t, len(errs), 1)
}

func TestValidateDefaultArgumentWithValuesIsValid(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg, "a", "b")

	testo.EqualValues(t, len(s.validate()), 0)
}

func TestVerifyMissingHandlerIsError(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	err := s.verify()

	testo.Error(t, err, true)
}

func makeServeServer(t *testing.T, handler Handler) *Server {

	t.Helper()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", handler)

	c.Param("id", OptDefaultArg|OptMultiple)

	c.Param("os", OptMultiple|OptEnv, "Windows", "macOS", "Linux")

	c.Param("no-patches", OptEnv|OptFlag)

	c.Param("all", OptFlag)

	return s
}

func TestServeCallsHandlerWithURL(t *testing.T) {

	var calls []string

	handler := func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	}

	s := makeServeServer(t, handler)

	err := s.Serve([]string{"cleanup", "--id", "1", "--os", "macOS"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?id=1&os=macOS")

	testo.EqualValues(t, len(calls), 1)
}

func TestServeDefaultCommand(t *testing.T) {

	var calls []string

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("id", OptDefaultArg|OptMultiple)

	err := s.Serve([]string{"1", "2"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?id=1%2C2")
}

func TestServeSetupValidationError(t *testing.T) {

	s := NewServer("myapp")

	s.DefaultCmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	err := s.Serve([]string{"backup"})

	testo.Error(t, err, true)
}

func TestServeMissingHandler(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	err := s.Serve([]string{"cleanup"})

	testo.Error(t, err, true)
}

func TestServeParseErrorPropagates(t *testing.T) {

	s := makeServeServer(t, func(u *url.URL) error { return nil })

	err := s.Serve([]string{"xyz"})

	testo.Error(t, err, true)
}

func TestServeNoCommandSpecified(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("id", OptMultiple)

	err := s.Serve([]string{})

	testo.Error(t, err, true)

	testo.EqualValues(t, strings.Contains(err.Error(), "missing args"), true)
}

func TestServeUnknownCommand(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("id", OptMultiple)

	err := s.Serve([]string{"xyz"})

	testo.Error(t, err, true)

	testo.EqualValues(t, strings.Contains(err.Error(), "unknown command"), true)
}

func TestServeEnvFillBeforeDefaults(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "macOS")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	var calls []string

	s := makeServeServer(t, func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	err := s.Serve([]string{"cleanup", "--id", "1"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?id=1&os=macOS")
}

func TestServeDefaultValueAppliedWhenNothingProvided(t *testing.T) {

	os.Unsetenv("MYAPP_CLEANUP_OS")

	os.Unsetenv("MYAPP_OS")

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("os", OptFirstValDefault, "Windows", "macOS", "Linux")

	err := s.Serve([]string{"cleanup"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?os=Windows")
}

func TestServeDefaultValueNotAppliedWhenUserProvided(t *testing.T) {

	os.Unsetenv("MYAPP_CLEANUP_OS")

	os.Unsetenv("MYAPP_OS")

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("os", OptFirstValDefault, "Windows", "macOS", "Linux")

	err := s.Serve([]string{"cleanup", "--os", "macOS"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?os=macOS")
}

func TestServeDefaultValueNotAppliedWhenEnvProvided(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "Linux")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("os", OptFirstValDefault|OptEnv, "Windows", "macOS", "Linux")

	err := s.Serve([]string{"cleanup"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?os=Linux")
}

func TestServeFlagEncodedAsTrue(t *testing.T) {

	var calls []string

	s := makeServeServer(t, func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	err := s.Serve([]string{"cleanup", "--all"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?all=true")
}

func TestServeMultipleValuesCommaJoined(t *testing.T) {

	var calls []string

	s := makeServeServer(t, func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	err := s.Serve([]string{"cleanup", "--id", "1", "2", "3"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?id=1%2C2%2C3")
}

func TestServeRequiredArgumentMissing(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("id", OptRequired)

	err := s.Serve([]string{"cleanup"})

	testo.Error(t, err, true)
}

func TestServeRequiredArgumentFilledByEnv(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ID", "1")

	defer os.Unsetenv("MYAPP_CLEANUP_ID")

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("id", OptRequired|OptEnv)

	err := s.Serve([]string{"cleanup"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?id=1")
}

func TestServeExclusiveArgumentsOnePresent(t *testing.T) {

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("flat", OptExclusive|OptFlag)

	c.Param("sharded", OptExclusive|OptFlag)

	err := s.Serve([]string{"cleanup", "--flat"})

	testo.Error(t, err, false)

	testo.EqualValues(t, calls[0], "cli://via/cleanup?flat=true")
}

func TestServeExclusiveArgumentsTwoPresentIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("flat", OptExclusive|OptFlag)

	c.Param("sharded", OptExclusive|OptFlag)

	err := s.Serve([]string{"cleanup", "--flat", "--sharded"})

	testo.Error(t, err, true)
}

func TestPrintCommandHelpCallsOutNoArguments(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("backup", nil)

	out := captureStdout(t, func() { s.printCommandHelp(c) })

	testo.EqualValues(t, strings.Contains(out, "Command has no arguments."), true)

	testo.EqualValues(t, strings.Contains(out, "Usage: myapp backup"), true)

	testo.EqualValues(t, strings.Contains(out, "[-arguments"), false)
}

func TestPrintCommandHelpWithArgumentsDoesNotCallOutNoArguments(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptMultiple)

	out := captureStdout(t, func() { s.printCommandHelp(c) })

	testo.EqualValues(t, strings.Contains(out, "Command has no arguments."), false)

	testo.EqualValues(t, strings.Contains(out, "Arguments:"), true)

	testo.EqualValues(t, strings.Contains(out, "[-arguments"), true)
}

func TestPrintCommandHelpPrintsBracketedOptionsAndDefaultMarker(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("lang-code", OptMultiple|OptEnv, "en", "ru")

	c.Param("layout", OptEnv|OptFirstValDefault, "flat", "sharded")

	out := captureStdout(t, func() { s.printCommandHelp(c) })

	testo.EqualValues(t, strings.Contains(out, "lang-code (supports multiple values, env), values: en, ru"), true)

	testo.EqualValues(t, strings.Contains(out, "layout (env), values: flat (default), sharded"), true)
}

func TestPrintCommandHelpPrintsDescription(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil, "Deletes temp files and stale backups.")

	out := captureStdout(t, func() { s.printCommandHelp(c) })

	testo.EqualValues(t, strings.Contains(out, "Deletes temp files and stale backups."), true)
}

func TestPrintCommandHelpPrintsMultipleDescriptionLines(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil, "First line.", "Second line.")

	out := captureStdout(t, func() { s.printCommandHelp(c) })

	testo.EqualValues(t, strings.Contains(out, "First line."), true)

	testo.EqualValues(t, strings.Contains(out, "Second line."), true)
}

func TestPrintCommandHelpDescriptionAppearsAfterUsageBeforeArguments(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil, "Deletes temp files.")

	c.Param("id", OptMultiple)

	out := captureStdout(t, func() { s.printCommandHelp(c) })

	usageIdx := strings.Index(out, "Usage:")

	descIdx := strings.Index(out, "Deletes temp files.")

	argsIdx := strings.Index(out, "Arguments:")

	testo.EqualValues(t, usageIdx >= 0 && descIdx > usageIdx && argsIdx > descIdx, true)
}

func TestPrintCommandHelpPrintsDefaultCommandDescription(t *testing.T) {

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil, "The default command.")

	out := captureStdout(t, func() { s.printCommandHelp(c) })

	testo.EqualValues(t, strings.Contains(out, "The default command."), true)
}

func TestSuggestCommandFindsCloseCommand(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("backup", nil)

	testo.EqualValues(t, s.suggestCommand("cleans"), "cleanup")
}

func TestSuggestCommandReturnsEmptyWhenTooFar(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	testo.EqualValues(t, s.suggestCommand("xyz"), "")
}

func TestServePrintsDidYouMeanForUnknownCommand(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", func(u *url.URL) error { return nil })

	out := captureStdout(t, func() { s.Serve([]string{"cleans"}) })

	testo.EqualValues(t, strings.Contains(out, "Did you mean \"cleanup\"?"), true)
}
