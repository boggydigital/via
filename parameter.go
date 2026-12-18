package via

import (
	"strconv"
	"strings"
)

// Opt configures a parameter. Only this package implements it, so the
// set of options stays closed and validated.
type Opt interface {
	apply(p *parameter)
}

// optKind is a presence-only option: on or off.
type optKind uint8

const (
	// OptDefaultArg marks the parameter as the default argument.
	OptDefaultArg optKind = iota + 1
	// OptMultiple marks the parameter as supporting multiple values.
	OptMultiple
	// OptEnv marks the parameter as reading from environment variables.
	OptEnv
	// OptRequired marks the parameter as required.
	OptRequired
	// OptFlag marks the parameter as a flag (presence-only, no values).
	OptFlag
	// OptExclusive marks the parameter as exclusive (at most one per command).
	OptExclusive
	// OptFirstValDefault marks the parameter as using its first value as the default.
	OptFirstValDefault
	// OptDashVal allows an unrestricted parameter to accept dash-prefixed values.
	OptDashVal
	// OptInt constrains parameter values to int64 (parseable via strconv.ParseInt).
	OptInt
)

func (k optKind) apply(p *parameter) { p.kinds[k] = true }

// valuesOpt carries data: the fixed set of allowed values.
type valuesOpt []string

// Values records the fixed set of allowed values for a parameter.
// It is the only option that carries data; values are deduplicated and
// validated once, at creation.
func Values(v ...string) Opt { return valuesOpt(v) }

func (v valuesOpt) apply(p *parameter) { p.values = append(p.values, v...) }

// parameter is a command parameter (e.g. id, os, no-patches).
type parameter struct {
	name        string
	kinds       map[optKind]bool
	values      []string
	description string
	errs        []error
}

// newParameter collects the options and validates once, so the order of
// options never matters.
func newParameter(name string, opts ...Opt) *parameter {

	p := &parameter{name: name, kinds: map[optKind]bool{}}

	for _, o := range opts {
		if o == nil {
			p.errs = append(p.errs, ErrNilOption(name))
			continue
		}
		o.apply(p)
	}

	p.finish()

	return p
}

// finish runs all conflict checks after every option is applied.
func (p *parameter) finish() {

	// A flag is presence-only: it takes no values and no value-needing options.
	if p.kinds[OptFlag] && (len(p.values) > 0 || p.kinds[OptMultiple] || p.kinds[OptFirstValDefault] || p.kinds[OptInt] || p.kinds[OptDashVal] || p.kinds[OptDefaultArg]) {
		p.errs = append(p.errs, ErrFlagTakesNoVals(p.name))
	}

	// First-val-default needs at least one value.
	if p.kinds[OptFirstValDefault] && len(p.values) == 0 {
		p.errs = append(p.errs, ErrFirstValDefaultRequiresVals(p.name))
	}

	// Required + first-val-default: a default value is always present.
	if p.kinds[OptRequired] && p.kinds[OptFirstValDefault] {
		p.errs = append(p.errs, ErrFirstValDefaultCannotBeRequired(p.name))
	}

	// Validate the fixed value set — flags take no values.
	if !p.kinds[OptFlag] {
		p.validateValues()
	}
}

// validateValues deduplicates the values, records invalid ones in the
// parameter's error list, and sets the values only when every value is valid.
func (p *parameter) validateValues() {

	seen := map[string]bool{}
	values := make([]string, 0, len(p.values))

	for _, v := range p.values {
		if seen[v] {
			continue
		}
		seen[v] = true
		values = append(values, v)
	}

	invalid := false

	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			p.errs = append(p.errs, ErrValEmpty)
			invalid = true
		} else if strings.Contains(v, ",") {
			p.errs = append(p.errs, ErrValContainsComma(v))
			invalid = true
		} else if p.kinds[OptInt] {
			if _, err := p.validateIntConstraint(v); err != nil {
				p.errs = append(p.errs, ErrValInvalid(v, p.name))
				invalid = true
			}
		}
	}

	if !invalid {
		p.values = values
	} else {
		p.values = nil
	}
}

func (p *parameter) hasOption(opt optKind) bool { return p.kinds[opt] }

func (p *parameter) isFlag() bool { return p.hasOption(OptFlag) }

func (p *parameter) allowsMultipleValues() bool { return p.hasOption(OptMultiple) }

func (p *parameter) isRequired() bool { return p.hasOption(OptRequired) }

func (p *parameter) supportsEnvValues() bool { return p.hasOption(OptEnv) }

func (p *parameter) isDefaultArgument() bool { return p.hasOption(OptDefaultArg) }

func (p *parameter) isExclusive() bool { return p.hasOption(OptExclusive) }

func (p *parameter) isFirstValueDefault() bool { return p.hasOption(OptFirstValDefault) }

func (p *parameter) allowsDashedValues() bool { return p.hasOption(OptDashVal) }

// validateIntConstraint verifies that the value parses as int64 when the
// parameter requires int values, and returns the canonical form.
// Returns the original value when the parameter does not require int or the
// value is invalid.
func (p *parameter) validateIntConstraint(value string) (string, error) {
	if !p.kinds[OptInt] {
		return value, nil
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return value, err
	}
	return strconv.FormatInt(n, 10), nil
}

func (p *parameter) defaultValue() (string, bool) {
	if p.isFirstValueDefault() && len(p.values) > 0 {
		return p.values[0], true
	}
	return "", false
}
