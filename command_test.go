package via

import (
	"errors"
	"testing"
)

func TestParamAddsParameter(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("id", OptDefaultArg|OptMultiple)

	p := c.matchParameter("id")

	equalValues(t, p.name, "id")

	equalValues(t, p.opts, OptDefaultArg|OptMultiple)

	equalValues(t, len(c.parameters), 1)
}

func TestParamRejectsEmptyName(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("", 0)

	equalValues(t, len(c.errs), 1)

	equalValues(t, errors.Is(c.errs[0], ErrParameterNameEmpty), true)
}

func TestParamRejectsWhitespaceName(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("   ", 0)

	equalValues(t, len(c.errs), 1)

	equalValues(t, c.errs[0].Error(), "via: parameter name cannot be empty")
}

func TestParamRejectsDuplicateName(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("id", 0)

	c.Param("id", 0)

	equalValues(t, len(c.errs), 1)

	equalValues(t, c.errs[0].Error(), `via: duplicate parameter name: "id"`)
}

func TestParamDoesNotAppendEmptyName(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("", 0)

	equalValues(t, len(c.parameters), 0)
}

func TestParamDoesNotAppendDuplicateName(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("id", 0)

	c.Param("id", 0)

	equalValues(t, len(c.parameters), 1)
}

func TestParamStripsName(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("  id  ", 0)

	p := c.matchParameter("id")

	equalValues(t, p.name, "id")
}

func TestParamSetsValues(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("os", OptMultiple, "Windows", "macOS", "Linux")

	p := c.matchParameter("os")

	deepEqual(t, p.values, []string{"Windows", "macOS", "Linux"})
}

func TestParamChains(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	result := c.Param("id", 0).Param("slug", 0)

	equalValues(t, result, c)

	equalValues(t, len(c.parameters), 2)
}

func TestIsDefault(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup", isDefault: true}

	equalValues(t, c.isDefault, true)
}

func TestIsNotDefault(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	equalValues(t, c.isDefault, false)
}

func TestMatchParameter(t *testing.T) {

	t.Parallel()

	c := &Command{name: "cleanup"}

	c.Param("id", 0)

	p := c.matchParameter("id")

	equalValues(t, p.name, "id")

	isNil(t, c.matchParameter("slug"), true)
}

func TestParamRejectsDashPrefixedName(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("-x", OptMultiple)

	err := s.verify()

	hasError(t, err, true)
}

func TestParamRejectsNameWithWhitespace(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("a b", OptMultiple)

	err := s.verify()

	hasError(t, err, true)
}

func TestParamRejectsNameWithEquals(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("k=v", OptMultiple)

	err := s.verify()

	hasError(t, err, true)
}

func TestParamRejectsOptUnknown(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("x", OptUnknown)

	err := s.verify()

	hasError(t, err, true)
}

func TestParamRejectsUndefinedOptionBits(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("x", 1<<40)

	err := s.verify()

	hasError(t, err, true)
}

func TestParamRejectsNonsenseCombination(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", noopHandler).Param("x", OptFlag|OptMultiple)

	err := s.verify()

	hasError(t, err, true)
}
