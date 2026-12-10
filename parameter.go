package via

import (
	"strings"
)

// Opt is a parameter option, expressed as a bitmask.
// Options are combined with the bitwise OR operator.
type Opt uint

const (
	// OptDefaultArg marks the parameter as the default argument.
	OptDefaultArg Opt = 1 << 0
	// OptMultiple marks the parameter as supporting multiple values.
	OptMultiple Opt = 1 << 1
	// OptEnv marks the parameter as reading from environment variables.
	OptEnv Opt = 1 << 2
	// OptRequired marks the parameter as required.
	OptRequired Opt = 1 << 3
	// OptFlag marks the parameter as a flag (presence-only, no values).
	OptFlag Opt = 1 << 4
	// OptExclusive marks the parameter as exclusive (at most one per command).
	OptExclusive Opt = 1 << 5
	// OptFirstValDefault marks the parameter as using its first value as the default.
	OptFirstValDefault Opt = 1 << 6
)

// parameter is a command parameter (e.g. id, os, no-patches).
type parameter struct {
	name   string
	opts   Opt
	values []string
	errs   []error
}

// setValues records the allowed values. Invalid values are recorded in the
// parameter's error list (surfaced from Serve()) and no values are set.
func (p *parameter) setValues(values ...string) *parameter {
	seen := map[string]bool{}
	invalid := false
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			p.errs = append(p.errs, ErrValueEmpty)
			invalid = true
		} else if strings.Contains(v, ",") {
			p.errs = append(p.errs, ErrValueContainsComma(v))
			invalid = true
		} else if seen[v] {
			p.errs = append(p.errs, ErrValueDuplicate(v))
			invalid = true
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

func (p *parameter) isFlag() bool { return p.hasOption(OptFlag) }

func (p *parameter) isMultiple() bool { return p.hasOption(OptMultiple) }

func (p *parameter) isRequired() bool { return p.hasOption(OptRequired) }

func (p *parameter) isEnvVar() bool { return p.hasOption(OptEnv) }

func (p *parameter) isDefaultArgument() bool { return p.hasOption(OptDefaultArg) }

func (p *parameter) isExclusive() bool { return p.hasOption(OptExclusive) }

func (p *parameter) firstValueIsDefault() bool { return p.hasOption(OptFirstValDefault) }

func (p *parameter) defaultValue() (string, bool) {
	if p.firstValueIsDefault() && len(p.values) > 0 {
		return p.values[0], true
	}
	return "", false
}
