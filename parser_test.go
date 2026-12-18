package via

import (
	"errors"
	"strings"
	"testing"
)

func makeParserServer(t *testing.T) *Server {

	t.Helper()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg, OptMultiple)

	c.Param("slug", OptMultiple)

	c.Param("os", OptMultiple, OptEnv, Values("Windows", "macOS", "Linux"))

	c.Param("no-patches", OptEnv, OptFlag)

	c.Param("all", OptFlag)

	return s
}

func TestParseCommandOnly(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup"})

	hasError(t, err, false)

	equalValues(t, request.command, "cleanup")
}

func TestParseCommandWithPrefix(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cl"})

	hasError(t, err, false)

	equalValues(t, request.command, "cleanup")
}

func TestParseUnknownCommand(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"xyz"})

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrCommandUnknown), true)
}

func TestParseEntryPointFlag(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	request, err := newParser(s).parse([]string{"-help"})

	hasError(t, err, false)

	equalValues(t, request.command, "help")
}

func TestParseEntryPointFlagCaseInsensitive(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	request, err := newParser(s).parse([]string{"-HELP"})

	hasError(t, err, false)

	equalValues(t, request.command, "help")
}

func TestParseEntryPointFlagConsumesRemainingTokens(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	request, err := newParser(s).parse([]string{"-help", "backup"})

	hasError(t, err, false)

	equalValues(t, request.command, "help")

	deepEqual(t, request.arguments["command"], []string{"backup"})
}

func TestParseEntryPointFlagOnlyForBuiltIns(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"-cleanup"})

	hasError(t, err, true)
}

func TestParseEntryPointFlagUnknownCommandFallsThrough(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	_, err := newParser(s).parse([]string{"-unknown"})

	hasError(t, err, true)
}

func TestParseEntryPointFlagLoneDashFallsThrough(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	_, err := newParser(s).parse([]string{"-"})

	hasError(t, err, true)
}

func TestStrictServerMatchesExactCommand(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp")

	s.Cmd("cleanup", nil)

	request, err := newParser(s).parse([]string{"cleanup"})

	hasError(t, err, false)

	equalValues(t, request.command, "cleanup")
}

func TestStrictServerRejectsPrefixCommandMatch(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp")

	s.Cmd("cleanup", nil)

	_, err := newParser(s).parse([]string{"cl"})

	hasError(t, err, true)
}

func TestStrictServerMatchesExactParameterMatch(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("slug")

	request, err := newParser(s).parse([]string{"cleanup", "--slug", "a"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["slug"], []string{"a"})
}

func TestStrictServerRejectsPrefixParameterMatch(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("slug")

	_, err := newParser(s).parse([]string{"cleanup", "--sla", "a"})

	hasError(t, err, true)
}

func TestStrictServerMatchesExactValueMatch(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", Values("Windows", "macOS", "Linux"))

	request, err := newParser(s).parse([]string{"cleanup", "--os", "Windows"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestStrictServerRejectsPrefixValueMatch(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", Values("Windows", "macOS", "Linux"))

	_, err := newParser(s).parse([]string{"cleanup", "--os", "Win"})

	hasError(t, err, true)
}

func TestStrictServerRejectsPrefixValueMatchInEnv(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "win"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	_, err := newParser(s).parse([]string{"cleanup"})

	hasError(t, err, true)
}

func TestParseFirstValueDefaultCanonicalizedForInt(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("n", OptInt, OptFirstValDefault, Values("007", "5"))

	request, err := newParser(s).parse([]string{"cleanup"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["n"], []string{"7"})
}

func TestParseFirstValueDefaultMatchesExplicitlyProvidedInt(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("n", OptInt, OptFirstValDefault, Values("007", "5"))

	request, err := newParser(s).parse([]string{"cleanup", "-n", "007"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["n"], []string{"7"})
}

func TestParseEntryPointFlagPrefixMatch(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	request, err := newParser(s).parse([]string{"-h"})

	hasError(t, err, false)

	equalValues(t, request.command, "help")
}

func TestParseEntryPointFlagAmbiguous(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("backup", nil)

	c2 := s.Cmd("bucket", nil)

	s.addGlobalFlag(c)

	s.addGlobalFlag(c2)

	_, err := newParser(s).parse([]string{"-b"})

	hasError(t, err, true)
}

func TestStrictServerRejectsFlagPrefixMatch(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp", BuiltinHelp)

	_, err := newParser(s).parse([]string{"-h"})

	hasError(t, err, true)
}

func TestStrictServerMatchesExactFlag(t *testing.T) {

	t.Parallel()

	s := NewStrictServer("myapp", BuiltinHelp)

	request, err := newParser(s).parse([]string{"-help"})

	hasError(t, err, false)

	equalValues(t, request.command, "help")
}

func TestParseEntryPointFlagAfterCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("cleanup", nil)

	_, err := newParser(s).parse([]string{"cleanup", "-help"})

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "only valid as the first argument"), true)

	equalValues(t, strings.Contains(err.Error(), "myapp help cleanup"), true)
}

func TestParseEntryPointFlagAfterCommandWithEquals(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp", BuiltinHelp)

	s.Cmd("cleanup", nil)

	_, err := newParser(s).parse([]string{"cleanup", "-help=x"})

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "only valid as the first argument"), true)
}

func TestParseDefaultCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	_, err := newParser(s).parse([]string{"xyz"})

	hasError(t, err, true)
}

func TestParseDefaultCommandBareTokenForDefaultArgument(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil)

	c.Param("id", OptDefaultArg, OptMultiple)

	request, err := newParser(s).parse([]string{"1", "2"})

	hasError(t, err, false)

	equalValues(t, request.command, "cleanup")

	deepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseDefaultCommandWithParameter(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil)

	c.Param("id", OptMultiple)

	request, err := newParser(s).parse([]string{"--id", "1"})

	hasError(t, err, false)

	equalValues(t, request.command, "cleanup")

	deepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseParameterWithValue(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "1"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseParameterWithMultipleValues(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "1", "2"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseParameterWithPrefix(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--i", "1"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseRepeatedParameterWithNoValueIsError(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--slug", "a", "--slug"})

	equalValues(t, strings.Contains(err.Error(), `missing value for "slug"`), true)
}

func TestParseMissingValueWhenNextTokenIsParameterIsError(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--slug", "--all"})

	equalValues(t, strings.Contains(err.Error(), `missing value for "slug"`), true)
}

func TestParseFlag(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--all"})

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, true)

	deepEqual(t, request.arguments["all"], []string{})
}

func TestParseFixedValuesExactMatch(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--os", "Windows"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestParseFixedValuesPrefixMatch(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--os", "win"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestParseFixedValuesInvalidIsError(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--os", "Solaris"})

	hasError(t, err, true)
}

func TestParseFixedValuesAmbiguousIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", Values("Windows", "Windows-Server"))

	_, err := newParser(s).parse([]string{"cleanup", "--os", "win"})

	hasError(t, err, true)
}

func TestParseDefaultArgumentBareToken(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "1"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseDefaultArgumentBareTokenWithPrefix(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "1", "2"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseBareTokenWithoutDefaultArgumentIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id")

	_, err := newParser(s).parse([]string{"cleanup", "1"})

	hasError(t, err, true)
}

func TestParseDashedValueForUnrestrictedParameterIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", OptMultiple)

	_, err := newParser(s).parse([]string{"cleanup", "--argument", "--foo", "--bar"})

	hasError(t, err, true)
}

func TestParseDashedValueForUnrestrictedParameterOptIn(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", OptMultiple, OptDashVal)

	request, err := newParser(s).parse([]string{"cleanup", "--argument", "--foo", "--bar"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["argument"], []string{"--foo", "--bar"})
}

func TestParseDashedEqualsForm(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--slug=a"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["slug"], []string{"a"})
}

func TestParseDashedEqualsFormFixedValues(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--os=Mac"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestParseDashedEqualsFormEmptyValueIsError(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--slug="})

	hasError(t, err, true)
}

func TestParseDashedEqualsFormUnknownTokenIsError(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--unknown=a"})

	hasError(t, err, true)
}

func TestParseDashedEqualsFormFlagIsError(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--all=true"})

	hasError(t, err, true)
}

func TestParseDashedEqualsFormStaysActiveForBareValues(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--slug=a", "b"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["slug"], []string{"a", "b"})
}

func TestParseDashedEqualsFormSplitsOnFirstEquals(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--slug=a=b"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["slug"], []string{"a=b"})
}

func TestParseDashedEqualsFormRejectsMissingValueBeforeNamedParameter(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--slug", "--id=5"})

	hasError(t, err, true)
}

func TestParseDashedEqualsFormEmptyNameIsError(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "-=x"})

	hasError(t, err, true)
}

func TestParseDashedEqualsFormAmbiguousPrefixIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("alpha")

	c.Param("alpine")

	_, err := newParser(s).parse([]string{"cleanup", "--a=x"})

	hasError(t, err, true)
}

func TestParseDashedEqualsFormIntCanonical(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	request, err := newParser(s).parse([]string{"cleanup", "--id=007"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"7"})
}

func TestParseDashedTokenForDefaultArgumentIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", OptDefaultArg)

	_, err := newParser(s).parse([]string{"cleanup", "--foo"})

	hasError(t, err, true)
}

func TestParseBareDashTokenIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id")

	_, err := newParser(s).parse([]string{"cleanup", "-"})

	hasError(t, err, true)
}

func TestParseBareDoubleDashTokenIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id")

	_, err := newParser(s).parse([]string{"cleanup", "--"})

	hasError(t, err, true)
}

func TestParseIntValueAccepted(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "42"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"42"})
}

func TestParseIntValueCanonicalized(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "042"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"42"})
}

func TestParseIntValueInvalid(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	_, err := newParser(s).parse([]string{"cleanup", "--id", "abc"})

	hasError(t, err, true)
}

func TestParseIntValueMultiple(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt, OptMultiple)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "1", "2"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseIntValueNegativeOptIn(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt, OptDashVal)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "-42"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"-42"})
}

func TestParseDashedValueForFixedSetParameter(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", Values("--foo", "--bar"))

	request, err := newParser(s).parse([]string{"cleanup", "--argument", "--foo"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["argument"], []string{"--foo"})
}

func TestParseDashedValueForFixedSetParameterInvalid(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", Values("--foo", "--bar"))

	_, err := newParser(s).parse([]string{"cleanup", "--argument", "--baz"})

	hasError(t, err, true)
}

func TestParseSingleValueParameterRejectsSecondValue(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id")

	_, err := newParser(s).parse([]string{"cleanup", "--id", "1", "2"})

	hasError(t, err, true)
}

func TestParseRequiredArgumentMissing(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptRequired)

	_, err := newParser(s).parse([]string{"cleanup"})

	hasError(t, err, true)
}

func TestParseRequiredFlagMissing(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptRequired, OptFlag)

	_, err := newParser(s).parse([]string{"cleanup"})

	hasError(t, err, true)
}

func TestParseRequiredFlagPresent(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptRequired, OptFlag)

	request, err := newParser(s).parse([]string{"cleanup", "--all"})

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, true)
}

func TestParseExclusiveArgumentsOnePresent(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("flat", OptExclusive, OptFlag)

	c.Param("sharded", OptExclusive, OptFlag)

	request, err := newParser(s).parse([]string{"cleanup", "--flat"})

	hasError(t, err, false)

	_, ok := request.arguments["flat"]

	equalValues(t, ok, true)
}

func TestParseExclusiveArgumentsTwoPresentIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("flat", OptExclusive, OptFlag)

	c.Param("sharded", OptExclusive, OptFlag)

	_, err := newParser(s).parse([]string{"cleanup", "--flat", "--sharded"})

	hasError(t, err, true)
}

func TestParseExclusiveArgumentsWithValues(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("flat", OptExclusive, Values("a", "b"))

	c.Param("sharded", OptExclusive, Values("c", "d"))

	request, err := newParser(s).parse([]string{"cleanup", "--flat", "a"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["flat"], []string{"a"})
}

func TestParseMissingArgs(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{})

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrArgsMissing), true)
}

func TestUrlCommandOnly(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	equalValues(t, r.Url().String(), "cli://via/cleanup")
}

func TestUrlSingleValue(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["id"] = append(r.arguments["id"], "1")

	equalValues(t, r.Url().String(), "cli://via/cleanup?id=1")
}

func TestUrlMultipleValues(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["id"] = append(r.arguments["id"], "1")

	r.arguments["id"] = append(r.arguments["id"], "2")

	equalValues(t, r.Url().String(), "cli://via/cleanup?id=1&id=2")
}

func TestUrlFlagEncodedAsTrue(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["all"] = []string{}

	equalValues(t, r.Url().String(), "cli://via/cleanup?all=true")
}

func TestUrlQueryKeysSorted(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["slug"] = append(r.arguments["slug"], "a")

	r.arguments["id"] = append(r.arguments["id"], "1")

	equalValues(t, r.Url().String(), "cli://via/cleanup?id=1&slug=a")
}

func TestUrlMultipleArgumentsSorted(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["os"] = append(r.arguments["os"], "macOS")

	r.arguments["id"] = append(r.arguments["id"], "1")

	r.arguments["all"] = []string{}

	equalValues(t, r.Url().String(), "cli://via/cleanup?all=true&id=1&os=macOS")
}

func TestUrlEmptyValuesEncodedAsTrue(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["id"] = []string{}

	equalValues(t, r.Url().String(), "cli://via/cleanup?id=true")
}

func TestParseAliasMatchesCanonicalCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"list"})

	hasError(t, err, false)

	equalValues(t, request.command, "cleanup")

	equalValues(t, c.name, "cleanup")
}

func TestParseAliasPrefixMatches(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"lis"})

	hasError(t, err, false)

	equalValues(t, request.command, "cleanup")
}

func TestParseAliasUrlPathCanonical(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"list"})

	hasError(t, err, false)

	equalValues(t, request.Url().String(), "cli://via/cleanup")
}

func TestParseAliasWithParameters(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"list", "--id", "42"})

	hasError(t, err, false)

	equalValues(t, request.Url().String(), "cli://via/cleanup?id=42")
}

func TestParseNamedParameterWithoutValueIsRejected(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", nil).Param("slug", OptMultiple)

	_, err := newParser(s).parse([]string{"cleanup", "-slug"})

	hasError(t, err, true)
}

func TestParseBlankTokensAreRejected(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", " ", "--id", "1"})

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrValEmpty), true)

	_, err = newParser(s).parse([]string{"cleanup", "--id", ""})

	hasError(t, err, true)

	equalValues(t, errors.Is(err, ErrValEmpty), true)
}

func TestMultipleValuesAreNotCommaJoined(t *testing.T) {

	t.Parallel()

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["slug"] = []string{"a", "b"}

	u := r.Url()

	values := u.Query()["slug"]

	if len(values) != 2 {
		t.Fatal("expected 2 values, got", values)
	}

	equalValues(t, values[0], "a")

	equalValues(t, values[1], "b")
}

func TestParseAmbiguousCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.Cmd("backup-all", nil)

	_, err := newParser(s).parse([]string{"back"})

	hasError(t, err, true)
}

func TestParseAmbiguousParameterPrefix(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("slug", OptMultiple)

	c.Param("slug-2", OptMultiple)

	_, err := newParser(s).parse([]string{"cleanup", "--s", "a"})

	hasError(t, err, true)
}

func TestParseDashedTokenWithNoActiveParameter(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	_, err := newParser(s).parse([]string{"cleanup", "--bogus"})

	hasError(t, err, true)
}

func TestParsePropagatesEnvErrors(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "Windows,macOS"})

	_, err := newParser(s).parse([]string{"cleanup"})

	hasError(t, err, true)
}

func FuzzParse(f *testing.F) {

	f.Add("cleanup")
	f.Add("cleanup\n--id\n1\n2")
	f.Add("cleanup\n--slug\na\nb")
	f.Add("cleanup\n-slug\na")
	f.Add("cleanup\n")
	f.Add("cleanup\n \n")

	f.Fuzz(func(t *testing.T, input string) {

		argv := strings.Split(input, "\n")

		s := makeParserServer(t)

		defer func() {
			if r := recover(); r != nil {
				t.Fatal("panic:", r)
			}
		}()

		req, err := newParser(s).parse(argv)

		if err != nil {
			return
		}

		// round-trip: the URL's query values match the request's arguments
		u := req.Url()

		for name, values := range req.arguments {
			got := u.Query()[name]

			if len(got) != len(values) {
				t.Fatalf("argument %q: expected %d values, got %d", name, len(values), len(got))
			}

			for i, value := range values {
				if got[i] != value {
					t.Fatalf("argument %q: expected value %q, got %q", name, value, got[i])
				}
			}
		}
	})
}

func TestParseIntValueCanonicalizesLeadingZeros(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "007"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"7"})
}

func TestParseBareValueAfterFlagGoesToDefaultArgument(t *testing.T) {

	t.Parallel()

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "-all", "5"})

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"5"})
}
