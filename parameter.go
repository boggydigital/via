package via

import (
	"fmt"
	"strconv"
	"strings"
)

// Opt is a parameter option, expressed as a bitmask.
// Each option occupies one bit; a uint supports up to 64 options
// (1 << 0 through 1 << 63).
type Opt uint

const (
	// OptUnknown is reserved and never used as an option.
	OptUnknown Opt = 1 << iota
	// OptDefaultArg marks the parameter as the default argument.
	OptDefaultArg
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

// parameter is a command parameter (e.g. id, os, no-patches).
type parameter struct {
	name        string
	opts        Opt
	values      []string
	description string
	errs        []error
}

// setValues records the allowed values. Invalid values are recorded in the
// parameter's error list (surfaced from Serve()) and no values are set.
func (p *parameter) setValues(values ...string) *parameter {
	seen := map[string]bool{}
	invalid := false
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			p.errs = append(p.errs, ErrValEmpty)
			invalid = true
		} else if strings.Contains(v, ",") {
			p.errs = append(p.errs, ErrValContainsComma(v))
			invalid = true
		} else if seen[v] {
			p.errs = append(p.errs, ErrValDuplicate(v))
			invalid = true
		} else if p.hasOption(OptInt) {
			if err := p.validateIntConstraint(v); err != nil {
				p.errs = append(p.errs, ErrValInvalid(v, p.name))
				invalid = true
			}
		}
		seen[v] = true
	}
	if !invalid {
		p.values = make([]string, len(values))
		copy(p.values, values)
	}
	return p
}

func (p *parameter) hasOption(opt Opt) bool { return p.opts&opt != 0 }

// renderOpts renders an Opt bitmask as a pipe-separated list of option names.
func renderOpts(opts Opt) string {
	const defined = OptDefaultArg | OptMultiple | OptEnv | OptRequired | OptFlag | OptExclusive | OptFirstValDefault | OptDashVal | OptInt

	var names []string

	for _, pair := range []struct {
		opt  Opt
		name string
	}{
		{OptDefaultArg, "OptDefaultArg"},
		{OptMultiple, "OptMultiple"},
		{OptEnv, "OptEnv"},
		{OptRequired, "OptRequired"},
		{OptFlag, "OptFlag"},
		{OptExclusive, "OptExclusive"},
		{OptFirstValDefault, "OptFirstValDefault"},
		{OptDashVal, "OptDashVal"},
		{OptInt, "OptInt"},
	} {
		if opts&pair.opt != 0 {
			names = append(names, pair.name)
		}
	}

	if opts&OptUnknown != 0 {
		names = append(names, "OptUnknown")
	}

	if opts&^defined&^OptUnknown != 0 {
		names = append(names, fmt.Sprintf("undefined bits 0x%x", opts&^defined&^OptUnknown))
	}

	return strings.Join(names, "|")
}

func (p *parameter) isFlag() bool { return p.hasOption(OptFlag) }

func (p *parameter) allowsMultipleValues() bool { return p.hasOption(OptMultiple) }

func (p *parameter) isRequired() bool { return p.hasOption(OptRequired) }

func (p *parameter) supportsEnvValues() bool { return p.hasOption(OptEnv) }

func (p *parameter) isDefaultArgument() bool { return p.hasOption(OptDefaultArg) }

func (p *parameter) isExclusive() bool { return p.hasOption(OptExclusive) }

func (p *parameter) isFirstValueDefault() bool { return p.hasOption(OptFirstValDefault) }

func (p *parameter) allowsDashedValues() bool { return p.hasOption(OptDashVal) }

// validateIntConstraint verifies that the value parses as int64 when the
// parameter requires int values. Returns nil otherwise.
func (p *parameter) validateIntConstraint(value string) error {
	if !p.hasOption(OptInt) {
		return nil
	}
	_, err := strconv.ParseInt(value, 10, 64)
	return err
}

func (p *parameter) defaultValue() (string, bool) {
	if p.isFirstValueDefault() && len(p.values) > 0 {
		return p.values[0], true
	}
	return "", false
}
