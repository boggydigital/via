package via

import (
	"testing"
)

func TestSetValuesSetsValues(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS", "Linux")

	deepEqual(t, p.values, []string{"Windows", "macOS", "Linux"})
}

func TestSetValuesRejectsEmptyValue(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os"}

	p.setValues("Windows", "")

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), "via: val cannot be empty")
}

func TestSetValuesRejectsWhitespaceValue(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os"}

	p.setValues("   ")

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), "via: val cannot be empty")
}

func TestSetValuesRejectsCommaValue(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os"}

	p.setValues("Windows,macOS")

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), `via: val cannot contain a comma: "Windows,macOS"`)
}

func TestSetValuesRejectsDuplicateValue(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS", "Windows")

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), `via: duplicate val: "Windows"`)
}

func TestSetValuesRejectsInvalidIntValue(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "id", opts: OptInt}

	p.setValues("1", "abc")

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), `via: val "abc" is not valid for id`)
}

func TestSetValuesAcceptsValidIntValues(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "id", opts: OptInt}

	p.setValues("1", "42")

	equalValues(t, len(p.errs), 0)

	deepEqual(t, p.values, []string{"1", "42"})
}

func TestSetValuesReplacesPreviousValues(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS")

	p.setValues("Linux")

	deepEqual(t, p.values, []string{"Linux"})
}

func TestHasOption(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os", opts: OptFlag}

	equalValues(t, p.hasOption(OptFlag), true)

	equalValues(t, p.hasOption(OptRequired), false)
}

func TestProperties(t *testing.T) {

	t.Parallel()

	p := &parameter{
		name: "os",
		opts: OptDefaultArg | OptMultiple | OptEnv | OptRequired | OptFlag | OptExclusive | OptFirstValDefault,
	}

	equalValues(t, p.isDefaultArgument(), true)

	equalValues(t, p.allowsMultipleValues(), true)

	equalValues(t, p.supportsEnvValues(), true)

	equalValues(t, p.isRequired(), true)

	equalValues(t, p.isFlag(), true)

	equalValues(t, p.isExclusive(), true)

	equalValues(t, p.isFirstValueDefault(), true)
}

func TestDefaultValueReturnsFirstValueWhenOptionSet(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os", opts: OptFirstValDefault}

	p.setValues("Windows", "macOS", "Linux")

	val, ok := p.defaultValue()

	equalValues(t, ok, true)

	equalValues(t, val, "Windows")
}

func TestDefaultValueReturnsNoneWhenOptionNotSet(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS")

	_, ok := p.defaultValue()

	equalValues(t, ok, false)
}

func TestDefaultValueReturnsNoneWhenNoValues(t *testing.T) {

	t.Parallel()

	p := &parameter{name: "os", opts: OptFirstValDefault}

	_, ok := p.defaultValue()

	equalValues(t, ok, false)
}

func TestOptValuesAreDistinct(t *testing.T) {

	t.Parallel()

	vals := []Opt{
		OptDefaultArg,
		OptMultiple,
		OptEnv,
		OptRequired,
		OptFlag,
		OptExclusive,
		OptFirstValDefault,
	}

	seen := map[Opt]bool{}

	for _, v := range vals {
		equalValues(t, seen[v], false)

		seen[v] = true
	}
}

func TestOptCount(t *testing.T) {

	t.Parallel()

	equalValues(t, len([]Opt{
		OptDefaultArg,
		OptMultiple,
		OptEnv,
		OptRequired,
		OptFlag,
		OptExclusive,
		OptFirstValDefault,
	}), 7)
}

func TestOptBitmaskCombines(t *testing.T) {

	t.Parallel()

	combined := OptFlag | OptRequired

	equalValues(t, combined&OptFlag != 0, true)

	equalValues(t, combined&OptRequired != 0, true)

	equalValues(t, combined&OptExclusive != 0, false)
}
