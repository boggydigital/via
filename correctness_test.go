package via

// Correctness tests — commented out while the findings are addressed one by one.
// Uncomment a test (and the import block) when its finding is fixed.

import (
	"strings"
	"testing"
)

// Finding 1 — a named parameter with no value is silently accepted.
func TestParseNamedParameterWithoutValueIsRejected(t *testing.T) {

	s := NewServer("myapp")

	s.Cmd("cleanup", nil).Param("slug", OptMultiple)

	_, err := newParser(s).parse([]string{"cleanup", "-slug"})

	hasError(t, err, true)
}

// Finding 2 — blank tokens are dropped before parsing.
func TestParseBlankTokensAreRejected(t *testing.T) {

	s := makeParserServer(t)

	_, err := newParser(s).parse([]string{"cleanup", " ", "--id", "1"})

	hasError(t, err, true)

	_, err = newParser(s).parse([]string{"cleanup", "--id", ""})

	hasError(t, err, true)
}

// Finding 3 — an alias or verb added later can silently shadow an earlier one.
func TestAliasShadowedByLaterVerbIsError(t *testing.T) {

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

// Finding 4 — a command and its own alias block unique-prefix matching.
// func TestPrefixMatchingWithAliasOfSameCommandDoesNotError(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("remove", noopHandler)
//
// 	s.Alias("remove", "rm")
//
// 	command, err := s.matchCommand("r")
//
// 	if err != nil {
// 		t.Fatal("expected no error, got", err)
// 	}
//
// 	equalValues(t, command.name, "remove")
// }

// Finding 5 — env variable names for hyphenated parameters can't be set from a shell.
// func TestHyphenatedParameterEnvKeyIsShellSafe(t *testing.T) {
//
// 	equalValues(t, argEnv("app", "cleanup", "lang-code"), "APP_CLEANUP_LANG_CODE")
// }

// Finding 6 — Describe depends on call order and reports errors in random order.
// func TestDescribeBeforeParamDoesNotError(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	c := s.Cmd("cleanup", noopHandler)
//
// 	c.Describe("", map[string]string{"x": "the x"})
//
// 	c.Param("x", OptMultiple)
//
// 	err := s.verify()
//
// 	hasError(t, err, false)
//
// 	var out strings.Builder
// 	err = s.printCommandHelp(c, &out)
//
// 	hasError(t, err, false)
//
// 	equalValues(t, strings.Contains(out.String(), "the x"), true)
// }
//
// func TestDescribeUnknownKeysAreReportedInSortedOrder(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	c := s.Cmd("cleanup", noopHandler)
//
// 	c.Describe("", map[string]string{
// 		"g": "1",
// 		"b": "2",
// 		"e": "3",
// 		"a": "4",
// 		"d": "5",
// 		"c": "6",
// 		"f": "7",
// 	})
//
// 	err := s.verify()
//
// 	if err == nil {
// 		t.Fatal("expected an error, got nil")
// 	}
//
// 	msg := err.Error()
//
// 	aIdx := strings.Index(msg, ""a"")
// 	bIdx := strings.Index(msg, ""b"")
// 	cIdx := strings.Index(msg, ""c"")
// 	dIdx := strings.Index(msg, ""d"")
// 	eIdx := strings.Index(msg, ""e"")
// 	fIdx := strings.Index(msg, ""f"")
// 	gIdx := strings.Index(msg, ""g"")
//
// 	equalValues(t, aIdx >= 0 && aIdx < bIdx && bIdx < cIdx && cIdx < dIdx && dIdx < eIdx && eIdx < fIdx && fIdx < gIdx, true)
// }
//
// func TestDescribeUnknownParameterErrorNamesTheCommand(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	c := s.Cmd("cleanup", noopHandler)
//
// 	c.Describe("", map[string]string{"alll": "the alll"})
//
// 	err := s.verify()
//
// 	if err == nil {
// 		t.Fatal("expected an error, got nil")
// 	}
//
// 	equalValues(t, strings.Contains(err.Error(), "cleanup"), true)
// }

// Finding 7 — parameter names and options are barely validated.
// func TestParamRejectsDashPrefixedName(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", noopHandler).Param("-x", OptMultiple)
//
// 	err := s.verify()
//
// 	hasError(t, err, true)
// }
//
// func TestParamRejectsNameWithWhitespace(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", noopHandler).Param("a b", OptMultiple)
//
// 	err := s.verify()
//
// 	hasError(t, err, true)
// }
//
// func TestParamRejectsNameWithEquals(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", noopHandler).Param("k=v", OptMultiple)
//
// 	err := s.verify()
//
// 	hasError(t, err, true)
// }
//
// func TestParamRejectsOptUnknown(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", noopHandler).Param("x", OptUnknown)
//
// 	err := s.verify()
//
// 	hasError(t, err, true)
// }
//
// func TestParamRejectsUndefinedOptionBits(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", noopHandler).Param("x", 1<<40)
//
// 	err := s.verify()
//
// 	hasError(t, err, true)
// }
//
// func TestParamRejectsNonsenseCombination(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", noopHandler).Param("x", OptFlag|OptMultiple)
//
// 	err := s.verify()
//
// 	hasError(t, err, true)
// }

// Finding 8 — errors are logged at Error level and also returned.
// func TestServeDoesNotLogReturnedErrors(t *testing.T) {
//
// 	var buf bytes.Buffer
//
// 	old := slog.Default()
//
// 	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
//
// 	defer slog.SetDefault(old)
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", noopHandler).Param("id", OptInt)
//
// 	s.Serve([]string{"cleanup", "--id", "not-a-number"})
//
// 	equalValues(t, strings.Contains(buf.String(), "ERROR"), false)
// }

// Finding 9 — ExitCode classifies by string prefix.
// func TestExitCodeHandlerViaPrefixedErrorIsExitOne(t *testing.T) {
//
// 	s := NewServer("myapp")
//
// 	s.Cmd("cleanup", func(u *url.URL) error {
// 		return errors.New("via: handler said something")
// 	})
//
// 	err := s.Serve([]string{"cleanup"})
//
// 	if err == nil {
// 		t.Fatal("expected an error, got nil")
// 	}
//
// 	equalValues(t, ExitCode(err), 1)
// }

// Finding 10 — multiple values are still joined with a comma.
// func TestMultipleValuesAreNotCommaJoined(t *testing.T) {
//
// 	r := &request{arguments: make(map[string][]string)}
//
// 	r.command = "cleanup"
//
// 	r.arguments["slug"] = []string{"a", "b"}
//
// 	u := r.Url()
//
// 	values := u.Query()["slug"]
//
// 	if len(values) != 2 {
// 		t.Fatal("expected 2 values, got", values)
// 	}
//
// 	equalValues(t, values[0], "a")
//
// 	equalValues(t, values[1], "b")
// }
