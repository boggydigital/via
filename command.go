package via

import (
	"net/url"
	"strings"
)

// Handler is called with the built URL for a command.
type Handler func(u *url.URL) error

type Command struct {
	name                string
	handler             Handler
	isDefault           bool
	description         string
	parameters          []*parameter
	aliases             []string
	errs                []error
	pendingDescriptions map[string]string
}

// Param adds a parameter and returns the command for chaining.
// Invalid names are recorded in the command's error list and the parameter
// is not added; invalid values are recorded and surface from Serve().
func (c *Command) Param(name string, opts Opt, values ...string) *Command {

	name = strings.TrimSpace(name)

	switch name {
	case "":
		c.errs = append(c.errs, ErrParameterNameEmpty)
		return c
	default:
		for _, p := range c.parameters {
			if p.name == name {
				c.errs = append(c.errs, ErrParameterNameDuplicate(name))
				return c
			}
		}
	}

	// Reject names that are not valid command-line flags.
	if strings.HasPrefix(name, "-") || strings.ContainsAny(name, " 	=") {
		c.errs = append(c.errs, ErrParameterNameInvalid(name))
		return c
	}

	// Reject opts outside the defined mask — unknown options and undefined bits.
	const definedOpts Opt = OptDefaultArg | OptMultiple | OptEnv | OptRequired | OptFlag | OptExclusive | OptFirstValDefault | OptDashVal | OptInt

	if opts&^definedOpts != 0 {
		c.errs = append(c.errs, ErrParameterOptionsInvalid(name, opts))
		return c
	}

	// Reject nonsense combinations — a flag is presence-only and takes no values.
	if opts&OptFlag != 0 && opts&(OptMultiple|OptFirstValDefault|OptInt|OptDashVal) != 0 {
		c.errs = append(c.errs, ErrParameterOptionsInvalid(name, opts))
		return c
	}

	param := &parameter{name: name, opts: opts, errs: make([]error, 0, 1)}

	if len(values) > 0 {
		param.setValues(values...)
	}

	c.parameters = append(c.parameters, param)

	return c
}

// Describe sets the command's description and the descriptions of the given
// parameters.
// The command description is set unconditionally (last call wins).
// Multi-line descriptions are provided with \n.
// Returns the command for chaining.
func (c *Command) Describe(commandDescription string, parameterDescriptions map[string]string) *Command {

	c.description = commandDescription

	for name, description := range parameterDescriptions {
		if p := c.matchParameter(name); p != nil {
			p.description = description
			continue
		}

		// Defer validation to verify() — the parameter may be added after Describe.
		if c.pendingDescriptions == nil {
			c.pendingDescriptions = make(map[string]string)
		}
		c.pendingDescriptions[name] = description
	}

	return c
}

func (c *Command) matchParameter(name string) *parameter {
	for _, p := range c.parameters {
		if p.name == name {
			return p
		}
	}
	return nil
}
