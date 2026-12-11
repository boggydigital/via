package via

import (
	"testing"

	"github.com/boggydigital/testo"
)

func makeParserServer(t *testing.T) *Server {

	t.Helper()

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptDefaultArg|OptMultiple)

	c.Param("slug", OptMultiple)

	c.Param("os", OptMultiple|OptEnv, "Windows", "macOS", "Linux")

	c.Param("no-patches", OptEnv|OptFlag)

	c.Param("all", OptFlag)

	return s
}

func TestParseCommandOnly(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.command, "cleanup")
}

func TestParseSkipsEmptyArgs(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "", "  ", "--id", "1"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.command, "cleanup")

	testo.DeepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseCommandWithPrefix(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cl"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.command, "cleanup")
}

func TestParseUnknownCommand(t *testing.T) {

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"xyz"})

	testo.Error(t, err, true)
}

func TestParseDefaultCommand(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("backup", nil)

	s.DefaultCmd("cleanup", nil)

	_, err := newParser(s).parse([]string{"xyz"})

	testo.Error(t, err, true)
}

func TestParseDefaultCommandBareTokenForDefaultArgument(t *testing.T) {

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil)

	c.Param("id", OptDefaultArg|OptMultiple)

	request, err := newParser(s).parse([]string{"1", "2"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.command, "cleanup")

	testo.DeepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseDefaultCommandWithParameter(t *testing.T) {

	s := NewServer("myapp")

	c := s.DefaultCmd("cleanup", nil)

	c.Param("id", OptMultiple)

	request, err := newParser(s).parse([]string{"--id", "1"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.command, "cleanup")

	testo.DeepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseParameterWithValue(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "1"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseParameterWithMultipleValues(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "1", "2"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseParameterWithPrefix(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--i", "1"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseFlag(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--all"})

	testo.Error(t, err, false)

	_, ok := request.arguments["all"]

	testo.EqualValues(t, ok, true)

	testo.DeepEqual(t, request.arguments["all"], []string{})
}

func TestParseFlagWithValueIsError(t *testing.T) {

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--all", "1"})

	testo.Error(t, err, true)
}

func TestParseFixedValuesExactMatch(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--os", "Windows"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestParseFixedValuesPrefixMatch(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "--os", "win"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestParseFixedValuesInvalidIsError(t *testing.T) {

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", "--os", "Solaris"})

	testo.Error(t, err, true)
}

func TestParseFixedValuesAmbiguousIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", 0, "Windows", "Windows-Server")

	_, err := newParser(s).parse([]string{"cleanup", "--os", "win"})

	testo.Error(t, err, true)
}

func TestParseDefaultArgumentBareToken(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "1"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1"})
}

func TestParseDefaultArgumentBareTokenWithPrefix(t *testing.T) {

	s := makeParserServer(t)

	request, err := newParser(s).parse([]string{"cleanup", "1", "2"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseBareTokenWithoutDefaultArgumentIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", 0)

	_, err := newParser(s).parse([]string{"cleanup", "1"})

	testo.Error(t, err, true)
}

func TestParseDashedValueForUnrestrictedParameterIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", OptMultiple)

	_, err := newParser(s).parse([]string{"cleanup", "--argument", "--foo", "--bar"})

	testo.Error(t, err, true)
}

func TestParseDashedValueForUnrestrictedParameterOptIn(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", OptMultiple|OptDashVal)

	request, err := newParser(s).parse([]string{"cleanup", "--argument", "--foo", "--bar"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["argument"], []string{"--foo", "--bar"})
}

func TestParseDashedTokenForDefaultArgumentIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", OptDefaultArg)

	_, err := newParser(s).parse([]string{"cleanup", "--foo"})

	testo.Error(t, err, true)
}

func TestParseBareDashTokenIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", 0)

	_, err := newParser(s).parse([]string{"cleanup", "-"})

	testo.Error(t, err, true)
}

func TestParseBareDoubleDashTokenIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", 0)

	_, err := newParser(s).parse([]string{"cleanup", "--"})

	testo.Error(t, err, true)
}

func TestParseIntValueAccepted(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "42"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"42"})
}

func TestParseIntValueStoredAsIs(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "042"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"042"})
}

func TestParseIntValueInvalid(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	_, err := newParser(s).parse([]string{"cleanup", "--id", "abc"})

	testo.Error(t, err, true)
}

func TestParseIntValueMultiple(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt|OptMultiple)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "1", "2"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1", "2"})
}

func TestParseIntValueNegativeOptIn(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt|OptDashVal)

	request, err := newParser(s).parse([]string{"cleanup", "--id", "-42"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"-42"})
}

func TestParseDashedValueForFixedSetParameter(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", 0, "--foo", "--bar")

	request, err := newParser(s).parse([]string{"cleanup", "--argument", "--foo"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["argument"], []string{"--foo"})
}

func TestParseDashedValueForFixedSetParameterInvalid(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("argument", 0, "--foo", "--bar")

	_, err := newParser(s).parse([]string{"cleanup", "--argument", "--baz"})

	testo.Error(t, err, true)
}

func TestParseSingleValueParameterRejectsSecondValue(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", 0)

	_, err := newParser(s).parse([]string{"cleanup", "--id", "1", "2"})

	testo.Error(t, err, true)
}

func TestParseRequiredArgumentMissing(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptRequired)

	_, err := newParser(s).parse([]string{"cleanup"})

	testo.Error(t, err, true)
}

func TestParseRequiredFlagMissing(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptRequired|OptFlag)

	_, err := newParser(s).parse([]string{"cleanup"})

	testo.Error(t, err, true)
}

func TestParseRequiredFlagPresent(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptRequired|OptFlag)

	request, err := newParser(s).parse([]string{"cleanup", "--all"})

	testo.Error(t, err, false)

	_, ok := request.arguments["all"]

	testo.EqualValues(t, ok, true)
}

func TestParseExclusiveArgumentsOnePresent(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("flat", OptExclusive|OptFlag)

	c.Param("sharded", OptExclusive|OptFlag)

	request, err := newParser(s).parse([]string{"cleanup", "--flat"})

	testo.Error(t, err, false)

	_, ok := request.arguments["flat"]

	testo.EqualValues(t, ok, true)
}

func TestParseExclusiveArgumentsTwoPresentIsError(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("flat", OptExclusive|OptFlag)

	c.Param("sharded", OptExclusive|OptFlag)

	_, err := newParser(s).parse([]string{"cleanup", "--flat", "--sharded"})

	testo.Error(t, err, true)
}

func TestParseExclusiveArgumentsWithValues(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("flat", OptExclusive, "a", "b")

	c.Param("sharded", OptExclusive, "c", "d")

	request, err := newParser(s).parse([]string{"cleanup", "--flat", "a"})

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["flat"], []string{"a"})
}

func TestParseMissingArgs(t *testing.T) {

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{})

	testo.Error(t, err, true)
}

func TestUrlCommandOnly(t *testing.T) {

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	testo.EqualValues(t, r.Url().String(), "cli://via/cleanup")
}

func TestUrlSingleValue(t *testing.T) {

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["id"] = append(r.arguments["id"], "1")

	testo.EqualValues(t, r.Url().String(), "cli://via/cleanup?id=1")
}

func TestUrlMultipleValuesCommaJoined(t *testing.T) {

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["id"] = append(r.arguments["id"], "1")

	r.arguments["id"] = append(r.arguments["id"], "2")

	testo.EqualValues(t, r.Url().String(), "cli://via/cleanup?id=1%2C2")
}

func TestUrlFlagEncodedAsTrue(t *testing.T) {

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["all"] = []string{}

	testo.EqualValues(t, r.Url().String(), "cli://via/cleanup?all=true")
}

func TestUrlQueryKeysSorted(t *testing.T) {

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["slug"] = append(r.arguments["slug"], "a")

	r.arguments["id"] = append(r.arguments["id"], "1")

	testo.EqualValues(t, r.Url().String(), "cli://via/cleanup?id=1&slug=a")
}

func TestUrlMultipleArgumentsSorted(t *testing.T) {

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["os"] = append(r.arguments["os"], "macOS")

	r.arguments["id"] = append(r.arguments["id"], "1")

	r.arguments["all"] = []string{}

	testo.EqualValues(t, r.Url().String(), "cli://via/cleanup?all=true&id=1&os=macOS")
}

func TestUrlEmptyValuesEncodedAsTrue(t *testing.T) {

	r := &request{arguments: make(map[string][]string)}

	r.command = "cleanup"

	r.arguments["id"] = []string{}

	testo.EqualValues(t, r.Url().String(), "cli://via/cleanup?id=true")
}

func TestParseAliasMatchesCanonicalCommand(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"list"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.command, "cleanup")

	testo.EqualValues(t, c.name, "cleanup")
}

func TestParseAliasPrefixMatches(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"lis"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.command, "cleanup")
}

func TestParseAliasUrlPathCanonical(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"list"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.Url().String(), "cli://via/cleanup")
}

func TestParseAliasWithParameters(t *testing.T) {

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptInt)

	s.Alias("cleanup", "list")

	request, err := newParser(s).parse([]string{"list", "--id", "42"})

	testo.Error(t, err, false)

	testo.EqualValues(t, request.Url().String(), "cli://via/cleanup?id=42")
}
