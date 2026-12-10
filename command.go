package via

import (
	"net/url"
	"strings"
)

// Handler is called with the built URL for a command.
type Handler func(u *url.URL) error

type Command struct {
	name       string
	handler    Handler
	isDefault  bool
	parameters []*parameter
	aliases    []string
	errs       []error
}

// Param adds a parameter and returns the command for chaining.
// Invalid names and values are recorded in the command's error list
// and surface from the server's Serve().
func (c *Command) Param(name string, opts Opt, values ...string) *Command {

	name = strings.TrimSpace(name)

	param := &parameter{name: name, opts: opts, errs: make([]error, 0, 1)}

	switch name {
	case "":
		c.errs = append(c.errs, ErrParameterNameEmpty)
	default:
		for _, p := range c.parameters {
			if p.name == name {
				c.errs = append(c.errs, ErrParameterNameDuplicate(name))
				break
			}
		}
	}

	c.parameters = append(c.parameters, param)
	if len(values) > 0 {
		param.setValues(values...)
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
