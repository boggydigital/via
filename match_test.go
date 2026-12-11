package via

import (
	"strings"
	"testing"

	"github.com/boggydigital/testo"
)

func TestUniquePrefixExactMatchWins(t *testing.T) {
	name, err := uniquePrefix([]string{"abc", "abcd"}, "abc", "command")
	testo.Error(t, err, false)
	testo.EqualValues(t, name, "abc")
}

func TestUniquePrefixUniquePrefixMatch(t *testing.T) {
	name, err := uniquePrefix([]string{"abc", "def"}, "a", "command")
	testo.Error(t, err, false)
	testo.EqualValues(t, name, "abc")
}

func TestUniquePrefixNoMatch(t *testing.T) {
	name, err := uniquePrefix([]string{"abc", "def"}, "xyz", "command")
	testo.Error(t, err, false)
	testo.EqualValues(t, name, "")
}

func TestUniquePrefixAmbiguousNamesCandidates(t *testing.T) {
	name, err := uniquePrefix([]string{"abc", "abd", "def"}, "ab", "command")
	testo.EqualValues(t, name, "")
	testo.Error(t, err, true)
	testo.EqualValues(t, strings.Contains(err.Error(), "abc"), true)
	testo.EqualValues(t, strings.Contains(err.Error(), "abd"), true)
}

func TestUniquePrefixAmbiguousIsDeterministic(t *testing.T) {
	_, err1 := uniquePrefix([]string{"abd", "abc"}, "ab", "command")
	_, err2 := uniquePrefix([]string{"abc", "abd"}, "ab", "command")
	testo.EqualValues(t, err1.Error(), err2.Error())
}

func TestUniquePrefixCaseInsensitive(t *testing.T) {
	name, err := uniquePrefix([]string{"Windows", "macOS"}, "win", "value")
	testo.Error(t, err, false)
	testo.EqualValues(t, name, "Windows")
}

func TestUniquePrefixExactMatchCaseInsensitive(t *testing.T) {
	name, err := uniquePrefix([]string{"Windows"}, "windows", "value")
	testo.Error(t, err, false)
	testo.EqualValues(t, name, "Windows")
}
