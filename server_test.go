package via

import (
	"bytes"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"testing"
)

func TestCmdAddsCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	equalValues(t, c.name, "cleanup")

	equalValues(t, len(s.commands), 1)
}

func TestCmdRejectsEmptyVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("", nil)

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrCommandVerbEmpty), true)
}

func TestCmdRejectsDuplicateVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("cleanup", nil)

	err := s.verify()

	hasError(t, err, true)
}

func TestCmdRejectsCaseInsensitiveDuplicateVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("Add", nil)

	s.Cmd("add", nil)

	err := s.verify()

	hasError(t, err, true)
}

func TestAliasRejectsCaseInsensitiveDuplicateAlias(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "BACKUP")

	s.Alias("cleanup", "backup")

	err := s.verify()

	hasError(t, err, true)
}

func TestValidateCatchesCaseInsensitiveVerbAndAliasCollision(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "restore")

	s.Cmd("RESTORE", nil)

	err := s.verify()

	hasError(t, err, true)
}

func TestValidateCatchesVerbCollidingWithAlias(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Alias("backup", "restore")

	s.Cmd("restore", nil)

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "restore"), true)
}

func TestValidateCatchesAliasCollidingWithVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	restore := s.Cmd("restore", nil)

	// Directly add the alias — the registration check would reject it,
	// so this exercises the validate() alias-duplicate branch.
	restore.aliases = append(restore.aliases, "backup")

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "backup"), true)
}

func TestAmbiguousCandidatesIncludesAliasOnlyMatch(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("download", nil)

	s.Cmd("extract", nil)

	s.Alias("extract", "down")

	c, err := s.matchCommand("do")

	isNil(t, c, true)

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "download"), true)

	equalValues(t, strings.Contains(err.Error(), "extract"), true)
}

func TestCmdDoesNotAppendEmptyVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("", nil)

	equalValues(t, len(s.commands), 0)
}

func TestCmdDoesNotAppendDuplicateVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("cleanup", nil)

	equalValues(t, len(s.commands), 1)
}

func TestCmdStripsVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("  cleanup  ", nil)

	equalValues(t, c.name, "cleanup")
}

func TestAliasAddsAliases(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list", "ls")

	deepEqual(t, c.aliases, []string{"list", "ls"})
}

func TestAliasStripsAliases(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	s.Alias("cleanup", "  list  ")

	deepEqual(t, c.aliases, []string{"list"})
}

func TestAliasRejectsUnknownVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Alias("bogus", "list")

	err := s.verify()

	hasError(t, err, true)
}

func TestAliasRejectsEmptyVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Alias("", "list")

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrCommandVerbEmpty), true)
}

func TestAliasRejectsEmptyAlias(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "")

	err := s.verify()

	hasError(t, err, true)
}

func TestAliasRejectsDuplicateAlias(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	s.Alias("cleanup", "list")

	err := s.verify()

	hasError(t, err, true)
}

func TestAliasRejectsAliasCollidingWithVerb(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("list", nil)

	s.Alias("cleanup", "list")

	err := s.verify()

	hasError(t, err, true)
}

func TestAliasRejectsAliasCollidingWithOtherAlias(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("list", nil)

	s.Alias("cleanup", "ls")

	s.Alias("list", "ls")

	err := s.verify()

	hasError(t, err, true)
}

func TestCmdStoresHandler(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	var handler Handler = func(u *url.URL) error { return nil }

	c := s.Cmd("cleanup", handler)

	equalValues(t, c.handler != nil, true)
}

func TestDefaultCmd(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil)

	equalValues(t, c.isDefault, true)
}

func TestCmdIsNotDefault(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	equalValues(t, c.isDefault, false)
}

func TestDefaultCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	equalValues(t, s.defaultCommand().name, "cleanup")
}

func TestDefaultCommandNoneWhenNoDefault(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	isNil(t, s.defaultCommand(), true)
}

func TestMatchCommandExact(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("cleanup", nil)

	c, err := s.matchCommand("backup")

	hasError(t, err, false)

	equalValues(t, c.name, "backup")
}

func TestMatchCommandUnique(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("cleanup", nil)

	c, err := s.matchCommand("b")

	hasError(t, err, false)

	equalValues(t, c.name, "backup")
}

func TestMatchCommandNoMatch(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	c, err := s.matchCommand("xyz")

	hasError(t, err, false)

	isNil(t, c, true)
}

func TestMatchCommandAmbiguous(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("backup-all", nil)

	c, err := s.matchCommand("bac")

	isNil(t, c, true)

	hasError(t, err, true)
}

func TestMatchCommandAmbiguousDedupesByCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("backup-all", nil)

	s.Alias("backup", "bck")

	_, err := s.matchCommand("b")

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "backup"), true)

	equalValues(t, strings.Contains(err.Error(), "backup-all"), true)

	equalValues(t, strings.Contains(err.Error(), "bck"), false)
}

func TestMatchParameterExact(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id")

	c.Param("slug")

	p, err := s.matchParameter(c, "id")

	hasError(t, err, false)

	equalValues(t, p.name, "id")
}

func TestMatchParameterUnique(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id")

	c.Param("slug")

	p, err := s.matchParameter(c, "s")

	hasError(t, err, false)

	equalValues(t, p.name, "slug")
}

func TestMatchParameterAmbiguous(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id")

	c.Param("id-all")

	p, err := s.matchParameter(c, "i")

	isNil(t, p, true)

	hasError(t, err, true)
}

func TestValidateValidServerHasNoErrors(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg, OptMultiple)

	c.Param("os", OptMultiple, OptEnv, Values("Windows", "macOS", "Linux"))

	equalValues(t, len(s.validate()), 0)
}

func TestValidateMultipleDefaultCommandsIsAnError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.DefaultCmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	errs := s.validate()

	equalValues(t, len(errs), 1)
}

func TestValidateMultipleDefaultArgumentsIsAnError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg)

	c.Param("slug", OptDefaultArg)

	errs := s.validate()

	equalValues(t, len(errs), 1)
}

func TestValidateDefaultArgumentCannotBeAFlag(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg, OptFlag)

	p := c.matchParameter("id")

	equalValues(t, len(p.errs), 1)
}

func TestValidateFirstValueIsDefaultRequiresValues(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptFirstValDefault)

	p := c.matchParameter("os")

	equalValues(t, len(p.errs), 1)
}

func TestValidateFirstValueIsDefaultWithValuesIsValid(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptFirstValDefault, Values("Windows", "macOS"))

	equalValues(t, len(s.validate()), 0)
}

func TestValidateRequiredFirstValueIsDefaultIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptRequired, OptFirstValDefault, Values("Windows", "macOS"))

	p := c.matchParameter("os")

	equalValues(t, len(p.errs), 1)
}

func TestValidateDefaultArgumentWithValuesIsValid(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg, Values("a", "b"))

	equalValues(t, len(s.validate()), 0)
}

func TestVerifyMissingHandlerIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	err := s.verify()

	hasError(t, err, true)
}

func TestVerifyRejectsEnvCollision(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", noopHandler)

	c.Param("lang-code", OptEnv)

	c.Param("lang_code", OptEnv)

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "share env var"), true)
}

func TestVerifyAcceptsDistinctEnvKeys(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", noopHandler)

	c.Param("lang-code", OptEnv)

	c.Param("download-types", OptEnv)

	err := s.verify()

	hasError(t, err, false)
}

func makeServeServer(t *testing.T, handler Handler) *Server {

	t.Helper()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", handler)

	c.Param("id", OptDefaultArg, OptMultiple)

	c.Param("os", OptMultiple, OptEnv, Values("Windows", "macOS", "Linux"))

	c.Param("no-patches", OptEnv, OptFlag)

	c.Param("all", OptFlag)

	return s
}

func TestServeCallsHandlerWithURL(t *testing.T) {

	t.Parallel()

	var calls []string

	handler := func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	}

	s := makeServeServer(t, handler)

	err := s.Serve([]string{"cleanup", "--id", "1", "--os", "macOS"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?id=1&os=macOS")

	equalValues(t, len(calls), 1)
}

func TestServeDefaultCommand(t *testing.T) {

	t.Parallel()

	var calls []string

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("id", OptDefaultArg, OptMultiple)

	err := s.Serve([]string{"1", "2"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?id=1&id=2")
}

func TestServeSetupValidationError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.DefaultCmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	err := s.Serve([]string{"backup"})

	hasError(t, err, true)
}

func TestServeMissingHandler(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	err := s.Serve([]string{"cleanup"})

	hasError(t, err, true)
}

func TestServeParseErrorPropagates(t *testing.T) {

	t.Parallel()

	s := makeServeServer(t, func(u *url.URL) error { return nil })

	err := s.Serve([]string{"xyz"})

	hasError(t, err, true)
}

func TestServeNoCommandSpecified(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("id", OptMultiple)

	err := s.Serve([]string{})

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "missing args"), true)
}

func TestServeUnknownCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("id", OptMultiple)

	err := s.Serve([]string{"xyz"})

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "unknown command"), true)
}

func TestServeEnvFillBeforeDefaults(t *testing.T) {

	t.Parallel()

	var calls []string

	s := makeServeServer(t, func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS"})

	err := s.Serve([]string{"cleanup", "--id", "1"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?id=1&os=macOS")
}

func TestServeDefaultValueAppliedWhenNothingProvided(t *testing.T) {

	t.Parallel()

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("os", OptFirstValDefault, Values("Windows", "macOS", "Linux"))

	s.getenv = getenvFromMap(map[string]string{})

	err := s.Serve([]string{"cleanup"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?os=Windows")
}

func TestServeDefaultValueNotAppliedWhenUserProvided(t *testing.T) {

	t.Parallel()

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("os", OptFirstValDefault, Values("Windows", "macOS", "Linux"))

	s.getenv = getenvFromMap(map[string]string{})

	err := s.Serve([]string{"cleanup", "--os", "macOS"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?os=macOS")
}

func TestServeDefaultValueNotAppliedWhenEnvProvided(t *testing.T) {

	t.Parallel()

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("os", OptFirstValDefault, OptEnv, Values("Windows", "macOS", "Linux"))

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "Linux"})

	err := s.Serve([]string{"cleanup"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?os=Linux")
}

func TestServeFlagEncodedAsTrue(t *testing.T) {

	t.Parallel()

	var calls []string

	s := makeServeServer(t, func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	err := s.Serve([]string{"cleanup", "--all"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?all=true")
}

func TestServeMultipleValues(t *testing.T) {

	t.Parallel()

	var calls []string

	s := makeServeServer(t, func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	err := s.Serve([]string{"cleanup", "--id", "1", "2", "3"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?id=1&id=2&id=3")
}

func TestServeRequiredArgumentMissing(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("id", OptRequired)

	err := s.Serve([]string{"cleanup"})

	hasError(t, err, true)
}

func TestServeRequiredArgumentFilledByEnv(t *testing.T) {

	t.Parallel()

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("id", OptRequired, OptEnv)

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "1"})

	err := s.Serve([]string{"cleanup"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?id=1")
}

func TestServeExclusiveArgumentsOnePresent(t *testing.T) {

	t.Parallel()

	var calls []string

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error {
		calls = append(calls, u.String())
		return nil
	})

	c.Param("flat", OptExclusive, OptFlag)

	c.Param("sharded", OptExclusive, OptFlag)

	err := s.Serve([]string{"cleanup", "--flat"})

	hasError(t, err, false)

	equalValues(t, calls[0], "cli://via/cleanup?flat=true")
}

func TestServeExclusiveArgumentsTwoPresentIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", func(u *url.URL) error { return nil })

	c.Param("flat", OptExclusive, OptFlag)

	c.Param("sharded", OptExclusive, OptFlag)

	err := s.Serve([]string{"cleanup", "--flat", "--sharded"})

	hasError(t, err, true)
}

func TestPrintCommandHelpCallsOutNoArguments(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("backup", nil)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "Command has no arguments."), true)

	equalValues(t, strings.Contains(out.String(), "Usage: myapp backup"), true)

	equalValues(t, strings.Contains(out.String(), "[-arguments"), false)
}

func TestPrintCommandHelpWithArgumentsDoesNotCallOutNoArguments(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptMultiple)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "Command has no arguments."), false)

	equalValues(t, strings.Contains(out.String(), "Arguments:"), true)

	equalValues(t, strings.Contains(out.String(), "[-arguments"), true)
}

func TestPrintCommandHelpPrintsBracketedOptionsAndDefaultMarker(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("lang-code", OptMultiple, OptEnv, Values("en", "ru"))

	c.Param("layout", OptEnv, OptFirstValDefault, Values("flat", "sharded"))

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "lang-code (supports multiple values, env MYAPP_CLEANUP_LANG_CODE), values: en, ru"), true)

	equalValues(t, strings.Contains(out.String(), "layout (env MYAPP_CLEANUP_LAYOUT), values: flat (default), sharded"), true)
}

func TestPrintCommandHelpPrintsIntMarker(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "id (numbers-only)"), true)
}

func TestPrintCommandHelpPrintsDashValuesMarker(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDashVal)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "id (allows -values)"), true)
}

func TestDescribePrintsCommandDescription(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Describe("The cleanup command.", nil)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "The cleanup command."), true)
}

func TestDescribeOverwritesCommandDescription(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil).Describe("Original.", nil)

	c.Describe("Updated.", nil)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "Updated."), true)

	equalValues(t, strings.Contains(out.String(), "Original."), false)
}

func TestDescribePrintsParameterDescription(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt).Describe("", map[string]string{"id": "The id to operate on."})

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "The id to operate on."), true)
}

func TestDescribePrintsMultipleDescriptionLines(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt).Describe("", map[string]string{"id": "First line.\nSecond line."})

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "First line."), true)

	equalValues(t, strings.Contains(out.String(), "Second line."), true)
}

func TestDescribeRecordsErrorForUnknownParameter(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt).Describe("", map[string]string{"unknown": "The id to operate on."})

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "unknown parameter"), true)
}

func TestPrintCommandHelpPrintsDescription(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil).Describe("Deletes temp files and stale backups.", nil)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "Deletes temp files and stale backups."), true)
}

func TestPrintCommandHelpPrintsMultipleDescriptionLines(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil).Describe("First line.\nSecond line.", nil)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "First line."), true)

	equalValues(t, strings.Contains(out.String(), "Second line."), true)
}

func TestPrintCommandHelpDescriptionAppearsAfterUsageBeforeArguments(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil).Describe("Deletes temp files.", nil)

	c.Param("id", OptMultiple)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	usageIdx := strings.Index(out.String(), "Usage:")

	descIdx := strings.Index(out.String(), "Deletes temp files.")

	argsIdx := strings.Index(out.String(), "Arguments:")

	equalValues(t, usageIdx >= 0 && descIdx > usageIdx && argsIdx > descIdx, true)
}

func TestPrintCommandHelpPrintsDefaultCommandDescription(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil).Describe("The default command.", nil)

	var out strings.Builder
	err := s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "The default command."), true)
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) {

	return 0, errors.New("write failed")
}

func TestPrintAppHelpPrintsHelpCommandDescription(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	var out strings.Builder
	err := s.printAppHelp(&out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "Use help '<command>' to learn more about a command."), true)
}

func TestPrintHelpWriteFailure(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	err := s.printHelp(nil, failingWriter{})

	hasError(t, err, true)

	c := s.commandByVerb("cleanup")

	err = s.printHelp(c, failingWriter{})

	hasError(t, err, true)
}

func TestPrintAppHelpReturnsErrorOnWriteFailure(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	err := s.printAppHelp(failingWriter{})

	hasError(t, err, true)
}

func TestPrintCommandHelpReturnsErrorOnWriteFailure(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	err := s.printCommandHelp(c, failingWriter{})

	hasError(t, err, true)
}

func TestSuggestCommandFindsCloseCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Cmd("backup", nil)

	equalValues(t, s.suggestCommand("cleans"), "cleanup")
}

func TestSuggestCommandReturnsEmptyWhenTooFar(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	equalValues(t, s.suggestCommand("xyz"), "")
}

func TestServePrintsDidYouMeanForUnknownCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", func(u *url.URL) error { return nil })

	var out strings.Builder
	s.errOut = &out
	s.Serve([]string{"cleans"})

	equalValues(t, strings.Contains(out.String(), "Did you mean \"cleanup\"?"), true)
}

func TestServePrintsAppHelpToStderrOnUsageError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", func(u *url.URL) error { return nil })

	var out strings.Builder
	s.errOut = &out
	s.Serve([]string{"xyz"})

	equalValues(t, strings.Contains(out.String(), "Usage: myapp"), true)
}

func TestServePrintsAppHelpToStderrOnMissingArgs(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", func(u *url.URL) error { return nil })

	var out strings.Builder
	s.errOut = &out
	s.Serve([]string{})

	equalValues(t, strings.Contains(out.String(), "Usage: myapp"), true)
}

func TestAliasShadowedByLaterVerbIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("a", noopHandler)

	s.Alias("a", "foo")

	s.Cmd("foo", noopHandler)

	err := s.verify()

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	equalValues(t, strings.Contains(err.Error(), "foo"), true)
}

func TestPrefixMatchingWithAliasOfSameCommandDoesNotError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("remove", noopHandler)

	s.Alias("remove", "rm")

	command, err := s.matchCommand("r")

	if err != nil {
		t.Fatal("expected no error, got", err)
	}

	equalValues(t, command.name, "remove")
}

func TestDescribeBeforeParamDoesNotError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", noopHandler)

	c.Describe("", map[string]string{"x": "the x"})

	c.Param("x", OptMultiple)

	err := s.verify()

	hasError(t, err, false)

	var out strings.Builder
	err = s.printCommandHelp(c, &out)

	hasError(t, err, false)

	equalValues(t, strings.Contains(out.String(), "the x"), true)
}

func TestDescribeUnknownKeysAreReportedInSortedOrder(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", noopHandler)

	c.Describe("", map[string]string{
		"g": "1",
		"b": "2",
		"e": "3",
		"a": "4",
		"d": "5",
		"c": "6",
		"f": "7",
	})

	err := s.verify()

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	msg := err.Error()

	aIdx := strings.Index(msg, "\"a\"")
	bIdx := strings.Index(msg, "\"b\"")
	cIdx := strings.Index(msg, "\"c\"")
	dIdx := strings.Index(msg, "\"d\"")
	eIdx := strings.Index(msg, "\"e\"")
	fIdx := strings.Index(msg, "\"f\"")
	gIdx := strings.Index(msg, "\"g\"")

	equalValues(t, aIdx >= 0 && aIdx < bIdx && bIdx < cIdx && cIdx < dIdx && dIdx < eIdx && eIdx < fIdx && fIdx < gIdx, true)
}

func TestDescribeUnknownParameterErrorNamesTheCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", noopHandler)

	c.Describe("", map[string]string{"alll": "the alll"})

	err := s.verify()

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	equalValues(t, strings.Contains(err.Error(), "cleanup"), true)
}

func TestServeDoesNotLogReturnedErrors(t *testing.T) {

	var buf bytes.Buffer

	old := slog.Default()

	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))

	defer slog.SetDefault(old)

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("id", OptInt)

	s.Serve([]string{"cleanup", "--id", "not-a-number"})

	equalValues(t, strings.Contains(buf.String(), "ERROR"), false)
}

func TestAppNameEmptyIsRejected(t *testing.T) {

	t.Parallel()

	s := NewServer("")

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrAppNameEmpty), true)
}

func TestFlagWithValuesIsRejected(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("all", OptFlag, Values("v1"))

	err := s.verify()

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "a flag takes no values"), true)
}

func TestServeSkipsBlankTokensInDidYouMeanLoop(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler)

	var out strings.Builder
	s.errOut = &out

	s.Serve([]string{" ", "cleans"})

	equalValues(t, strings.Contains(out.String(), "Did you mean \"cleanup\"?"), true)
}

type failWriter struct {
	limit   int
	written int
}

func (w *failWriter) Write(p []byte) (int, error) {

	if w.written+len(p) > w.limit {
		return 0, errors.New("write failed")
	}

	w.written += len(p)

	return len(p), nil
}

func TestPrintAppHelpWriteFailure(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("cleanup", nil)

	var out strings.Builder

	if err := s.printAppHelp(&out); err != nil {
		t.Fatal("expected no error, got", err)
	}

	total := out.Len()

	for n := 0; n < total; n++ {
		w := &failWriter{limit: n}

		if err := s.printAppHelp(w); err == nil {
			t.Fatal("expected an error at N =", n)
		}
	}
}

func TestPrintCommandHelpWriteFailure(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	c := s.commandByVerb("cleanup")

	c.Describe("Clean up old files", map[string]string{"os": "the operating system"})

	var out strings.Builder

	if err := s.printCommandHelp(c, &out); err != nil {
		t.Fatal("expected no error, got", err)
	}

	total := out.Len()

	for n := 0; n < total; n++ {
		w := &failWriter{limit: n}

		if err := s.printCommandHelp(c, w); err == nil {
			t.Fatal("expected an error at N =", n)
		}
	}
}
