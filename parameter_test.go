package via

import (
	"testing"
)

func TestValuesSetsValues(t *testing.T) {

	t.Parallel()

	p := newParameter("os", Values("Windows", "macOS", "Linux"))

	deepEqual(t, p.values, []string{"Windows", "macOS", "Linux"})
}

func TestValuesRejectsEmptyValue(t *testing.T) {

	t.Parallel()

	p := newParameter("os", Values("Windows", ""))

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), "via: val cannot be empty")
}

func TestValuesRejectsWhitespaceValue(t *testing.T) {

	t.Parallel()

	p := newParameter("os", Values("   "))

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), "via: val cannot be empty")
}

func TestValuesRejectsCommaValue(t *testing.T) {

	t.Parallel()

	p := newParameter("os", Values("Windows,macOS"))

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), `via: val cannot contain a comma: "Windows,macOS"`)
}

func TestValuesDeduplicatesValues(t *testing.T) {

	t.Parallel()

	p := newParameter("os", Values("Windows", "macOS", "Windows"))

	equalValues(t, len(p.errs), 0)

	deepEqual(t, p.values, []string{"Windows", "macOS"})
}

func TestValuesRejectsInvalidIntValue(t *testing.T) {

	t.Parallel()

	p := newParameter("id", OptInt, Values("1", "abc"))

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), `via: val "abc" is not valid for id`)
}

func TestValuesAcceptsValidIntValues(t *testing.T) {

	t.Parallel()

	p := newParameter("id", OptInt, Values("1", "42"))

	equalValues(t, len(p.errs), 0)

	deepEqual(t, p.values, []string{"1", "42"})
}

func TestValuesMergesAcrossCalls(t *testing.T) {

	t.Parallel()

	p := newParameter("os", Values("Windows"), Values("macOS"))

	equalValues(t, len(p.errs), 0)

	deepEqual(t, p.values, []string{"Windows", "macOS"})
}

func TestNilOptionIsError(t *testing.T) {

	t.Parallel()

	p := newParameter("os", nil)

	equalValues(t, len(p.errs), 1)

	equalValues(t, p.errs[0].Error(), `via: nil option for parameter "os"`)
}

func TestHasOption(t *testing.T) {

	t.Parallel()

	p := newParameter("os", OptFlag)

	equalValues(t, p.hasOption(OptFlag), true)

	equalValues(t, p.hasOption(OptRequired), false)
}

func TestProperties(t *testing.T) {

	t.Parallel()

	p := newParameter("os", OptDefaultArg, OptMultiple, OptEnv, OptRequired, OptFlag, OptExclusive, OptFirstValDefault)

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

	p := newParameter("os", OptFirstValDefault, Values("Windows", "macOS", "Linux"))

	val, ok := p.defaultValue()

	equalValues(t, ok, true)

	equalValues(t, val, "Windows")
}

func TestDefaultValueReturnsNoneWhenOptionNotSet(t *testing.T) {

	t.Parallel()

	p := newParameter("os", Values("Windows", "macOS"))

	_, ok := p.defaultValue()

	equalValues(t, ok, false)
}

func TestDefaultValueReturnsNoneWhenNoValues(t *testing.T) {

	t.Parallel()

	p := newParameter("os", OptFirstValDefault)

	_, ok := p.defaultValue()

	equalValues(t, ok, false)
}

func TestOptKindsAreDistinct(t *testing.T) {

	t.Parallel()

	vals := []optKind{
		OptDefaultArg,
		OptMultiple,
		OptEnv,
		OptRequired,
		OptFlag,
		OptExclusive,
		OptFirstValDefault,
		OptDashVal,
		OptInt,
	}

	seen := map[optKind]bool{}

	for _, v := range vals {
		equalValues(t, seen[v], false)

		seen[v] = true
	}
}
