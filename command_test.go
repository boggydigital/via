package via

import (
	"testing"

	"github.com/boggydigital/testo"
)

func TestParamAddsParameter(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("id", OptDefaultArg|OptMultiple)

	p := c.matchParameter("id")

	testo.EqualValues(t, p.name, "id")

	testo.EqualValues(t, p.opts, OptDefaultArg|OptMultiple)

	testo.EqualValues(t, len(c.parameters), 1)
}

func TestParamRejectsEmptyName(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("", 0)

	testo.EqualValues(t, len(c.errs), 1)

	testo.EqualValues(t, c.errs[0].Error(), "via: parameter name cannot be empty")
}

func TestParamRejectsWhitespaceName(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("   ", 0)

	testo.EqualValues(t, len(c.errs), 1)

	testo.EqualValues(t, c.errs[0].Error(), "via: parameter name cannot be empty")
}

func TestParamRejectsDuplicateName(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("id", 0)

	c.Param("id", 0)

	testo.EqualValues(t, len(c.errs), 1)

	testo.EqualValues(t, c.errs[0].Error(), `via: duplicate parameter name: "id"`)
}

func TestParamDoesNotAppendEmptyName(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("", 0)

	testo.EqualValues(t, len(c.parameters), 0)
}

func TestParamDoesNotAppendDuplicateName(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("id", 0)

	c.Param("id", 0)

	testo.EqualValues(t, len(c.parameters), 1)
}

func TestParamStripsName(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("  id  ", 0)

	p := c.matchParameter("id")

	testo.EqualValues(t, p.name, "id")
}

func TestParamSetsValues(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("os", OptMultiple, "Windows", "macOS", "Linux")

	p := c.matchParameter("os")

	testo.DeepEqual(t, p.values, []string{"Windows", "macOS", "Linux"})
}

func TestParamChains(t *testing.T) {

	c := &Command{name: "cleanup"}

	result := c.Param("id", 0).Param("slug", 0)

	testo.EqualValues(t, result, c)

	testo.EqualValues(t, len(c.parameters), 2)
}

func TestIsDefault(t *testing.T) {

	c := &Command{name: "cleanup", isDefault: true}

	testo.EqualValues(t, c.isDefault, true)
}

func TestIsNotDefault(t *testing.T) {

	c := &Command{name: "cleanup"}

	testo.EqualValues(t, c.isDefault, false)
}

func TestMatchParameter(t *testing.T) {

	c := &Command{name: "cleanup"}

	c.Param("id", 0)

	p := c.matchParameter("id")

	testo.EqualValues(t, p.name, "id")

	testo.Nil(t, c.matchParameter("slug"), true)
}
