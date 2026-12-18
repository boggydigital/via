package via

import (
	"strings"
	"testing"
)

func TestUniquePrefixExactMatchWins(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	name, err := s.uniquePrefix([]string{"abc", "abcd"}, "abc", "command")

	hasError(t, err, false)

	equalValues(t, name, "abc")
}

func TestUniquePrefixUniquePrefixMatch(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	name, err := s.uniquePrefix([]string{"abc", "def"}, "a", "command")

	hasError(t, err, false)

	equalValues(t, name, "abc")
}

func TestUniquePrefixNoMatch(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	name, err := s.uniquePrefix([]string{"abc", "def"}, "xyz", "command")

	hasError(t, err, false)

	equalValues(t, name, "")
}

func TestUniquePrefixAmbiguousNamesCandidates(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	name, err := s.uniquePrefix([]string{"abc", "abd", "def"}, "ab", "command")

	equalValues(t, name, "")

	hasError(t, err, true)

	equalValues(t, strings.Contains(err.Error(), "abc"), true)

	equalValues(t, strings.Contains(err.Error(), "abd"), true)
}

func TestUniquePrefixAmbiguousIsDeterministic(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	_, err1 := s.uniquePrefix([]string{"abd", "abc"}, "ab", "command")

	_, err2 := s.uniquePrefix([]string{"abc", "abd"}, "ab", "command")

	equalValues(t, err1.Error(), err2.Error())
}

func TestUniquePrefixCaseInsensitive(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	name, err := s.uniquePrefix([]string{"Windows", "macOS"}, "win", "value")

	hasError(t, err, false)

	equalValues(t, name, "Windows")
}

func TestUniquePrefixExactMatchCaseInsensitive(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	name, err := s.uniquePrefix([]string{"Windows"}, "windows", "value")

	hasError(t, err, false)

	equalValues(t, name, "Windows")
}

func TestSuggestionThresholdScalesByLength(t *testing.T) {

	t.Parallel()

	equalValues(t, suggestionThreshold("ls"), 1)

	equalValues(t, suggestionThreshold("abc"), 1)

	equalValues(t, suggestionThreshold("abcd"), 2)

	equalValues(t, suggestionThreshold("cleans"), 2)

	equalValues(t, suggestionThreshold("cleanup"), 3)
}

func TestLevenshteinDistanceWorksOnRunes(t *testing.T) {

	t.Parallel()

	equalValues(t, levenshteinDistance("héllo", "hello"), 1)

	equalValues(t, levenshteinDistance("café", "café"), 0)
}

func TestMatchSuggestionRejectsShortTokenMismatch(t *testing.T) {

	t.Parallel()

	equalValues(t, matchSuggestion("ls", []string{"rm", "up", "cd"}), "")
}
