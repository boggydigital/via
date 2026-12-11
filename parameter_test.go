package via

import (
	"testing"

	"github.com/boggydigital/testo"
)

func TestSetValuesSetsValues(t *testing.T) {

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS", "Linux")

	testo.DeepEqual(t, p.values, []string{"Windows", "macOS", "Linux"})
}

func TestSetValuesRejectsEmptyValue(t *testing.T) {

	p := &parameter{name: "os"}

	p.setValues("Windows", "")

	testo.EqualValues(t, len(p.errs), 1)

	testo.EqualValues(t, p.errs[0].Error(), "via: val cannot be empty")
}

func TestSetValuesRejectsWhitespaceValue(t *testing.T) {

	p := &parameter{name: "os"}

	p.setValues("   ")

	testo.EqualValues(t, len(p.errs), 1)

	testo.EqualValues(t, p.errs[0].Error(), "via: val cannot be empty")
}

func TestSetValuesRejectsCommaValue(t *testing.T) {

	p := &parameter{name: "os"}

	p.setValues("Windows,macOS")

	testo.EqualValues(t, len(p.errs), 1)

	testo.EqualValues(t, p.errs[0].Error(), `via: val cannot contain a comma: "Windows,macOS"`)
}

func TestSetValuesRejectsDuplicateValue(t *testing.T) {

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS", "Windows")

	testo.EqualValues(t, len(p.errs), 1)

	testo.EqualValues(t, p.errs[0].Error(), `via: duplicate val: "Windows"`)
}

func TestSetValuesRejectsInvalidIntValue(t *testing.T) {

	p := &parameter{name: "id", opts: OptInt}

	p.setValues("1", "abc")

	testo.EqualValues(t, len(p.errs), 1)

	testo.EqualValues(t, p.errs[0].Error(), `via: val "abc" is not valid for id`)
}

func TestSetValuesAcceptsValidIntValues(t *testing.T) {

	p := &parameter{name: "id", opts: OptInt}

	p.setValues("1", "42")

	testo.EqualValues(t, len(p.errs), 0)

	testo.DeepEqual(t, p.values, []string{"1", "42"})
}

func TestSetValuesReplacesPreviousValues(t *testing.T) {

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS")

	p.setValues("Linux")

	testo.DeepEqual(t, p.values, []string{"Linux"})
}

func TestHasOption(t *testing.T) {

	p := &parameter{name: "os", opts: OptFlag}

	testo.EqualValues(t, p.hasOption(OptFlag), true)

	testo.EqualValues(t, p.hasOption(OptRequired), false)
}

func TestProperties(t *testing.T) {

	p := &parameter{
		name: "os",
		opts: OptDefaultArg | OptMultiple | OptEnv | OptRequired | OptFlag | OptExclusive | OptFirstValDefault,
	}

	testo.EqualValues(t, p.isDefaultArgument(), true)

	testo.EqualValues(t, p.allowsMultipleValues(), true)

	testo.EqualValues(t, p.supportsEnvValues(), true)

	testo.EqualValues(t, p.isRequired(), true)

	testo.EqualValues(t, p.isFlag(), true)

	testo.EqualValues(t, p.isExclusive(), true)

	testo.EqualValues(t, p.isFirstValueDefault(), true)
}

func TestDefaultValueReturnsFirstValueWhenOptionSet(t *testing.T) {

	p := &parameter{name: "os", opts: OptFirstValDefault}

	p.setValues("Windows", "macOS", "Linux")

	val, ok := p.defaultValue()

	testo.EqualValues(t, ok, true)

	testo.EqualValues(t, val, "Windows")
}

func TestDefaultValueReturnsNoneWhenOptionNotSet(t *testing.T) {

	p := &parameter{name: "os"}

	p.setValues("Windows", "macOS")

	_, ok := p.defaultValue()

	testo.EqualValues(t, ok, false)
}

func TestDefaultValueReturnsNoneWhenNoValues(t *testing.T) {

	p := &parameter{name: "os", opts: OptFirstValDefault}

	_, ok := p.defaultValue()

	testo.EqualValues(t, ok, false)
}

func TestOptValuesAreDistinct(t *testing.T) {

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
		testo.EqualValues(t, seen[v], false)

		seen[v] = true
	}
}

func TestOptCount(t *testing.T) {

	testo.EqualValues(t, len([]Opt{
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

	combined := OptFlag | OptRequired

	testo.EqualValues(t, combined&OptFlag != 0, true)

	testo.EqualValues(t, combined&OptRequired != 0, true)

	testo.EqualValues(t, combined&OptExclusive != 0, false)
}
