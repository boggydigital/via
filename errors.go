package via

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// viaErrorPfx prefixes every error message produced by this package.
const viaErrorPfx = "via: "

var (
	// ErrAppNameEmpty is returned when the app name is empty.
	ErrAppNameEmpty = errors.New(viaErrorPfx + "app name cannot be empty")

	// ErrCommandVerbEmpty is returned when a command verb is empty.
	ErrCommandVerbEmpty = errors.New(viaErrorPfx + "command verb cannot be empty")

	// ErrParameterNameEmpty is returned when a parameter name is empty.
	ErrParameterNameEmpty = errors.New(viaErrorPfx + "parameter name cannot be empty")

	// ErrValEmpty is returned when a val is empty.
	ErrValEmpty = errors.New(viaErrorPfx + "val cannot be empty")

	// ErrBuiltinUnknown is returned when the built-in command is unknown.
	ErrBuiltinUnknown = errors.New(viaErrorPfx + "unknown built-in command")

	// ErrArgsMissing is returned when no command is specified.
	ErrArgsMissing = errors.New(viaErrorPfx + "missing args")

	// ErrCommandUnknown is returned when the command is unknown.
	ErrCommandUnknown = errors.New(viaErrorPfx + "unknown command")
)

// ErrCommandVerbDuplicate reports a duplicate command verb.
func ErrCommandVerbDuplicate(verb string) error {
	return errors.New(viaErrorPfx + "duplicate command verb: " + strconv.Quote(verb))
}

// ErrCommandVerbUnknown reports an alias for a verb that is not a known command.
func ErrCommandVerbUnknown(verb string) error {
	return errors.New(viaErrorPfx + "unknown command: " + strconv.Quote(verb))
}

// ErrAliasEmpty reports an empty alias.
func ErrAliasEmpty() error {
	return errors.New(viaErrorPfx + "alias cannot be empty")
}

// ErrAliasDuplicate reports a duplicate alias.
func ErrAliasDuplicate(alias string) error {
	return errors.New(viaErrorPfx + "duplicate alias: " + strconv.Quote(alias))
}

// ErrParameterNameDuplicate reports a duplicate parameter name.
func ErrParameterNameDuplicate(name string) error {
	return errors.New(viaErrorPfx + "duplicate parameter name: " + strconv.Quote(name))
}

// ErrValContainsComma reports a val that contains a comma.
func ErrValContainsComma(val string) error {
	return errors.New(viaErrorPfx + "val cannot contain a comma: " + strconv.Quote(val))
}

// ErrValDuplicate reports a duplicate val.
func ErrValDuplicate(val string) error {
	return errors.New(viaErrorPfx + "duplicate val: " + strconv.Quote(val))
}

// ErrDefaultCommandsMultiple reports multiple default commands.
func ErrDefaultCommandsMultiple(names ...string) error {
	return errors.New(viaErrorPfx + "multiple default commands: " + strings.Join(names, ", "))
}

// ErrDefaultArgsMultiple reports multiple default args for a command.
func ErrDefaultArgsMultiple(command string, names ...string) error {
	return fmt.Errorf(viaErrorPfx+"%s: multiple default args: %s", command, strings.Join(names, ", "))
}

// ErrDefaultArgCannotBeFlag reports a default arg that is a flag.
func ErrDefaultArgCannotBeFlag(command, name string) error {
	return fmt.Errorf(viaErrorPfx+"%s: default arg %q cannot be a flag", command, name)
}

// ErrFlagVal reports a flag that takes vals.
func ErrFlagVal(command, name string) error {
	return fmt.Errorf(viaErrorPfx+"%s: flag %q cannot have vals", command, name)
}

// ErrFirstValIsDefaultRequiresVals reports a parameter with
// first-val-is-default but no vals.
func ErrFirstValIsDefaultRequiresVals(command, name string) error {
	return fmt.Errorf(viaErrorPfx+"%s: parameter %q has first-val-is-default but no vals", command, name)
}

// ErrFirstValIsDefaultCannotBeRequired reports a parameter that is both
// required and first-val-is-default.
func ErrFirstValIsDefaultCannotBeRequired(command, name string) error {
	return fmt.Errorf(viaErrorPfx+"%s: parameter %q cannot be both required and first-val-is-default", command, name)
}

// ErrTokenUnknown reports an unknown token.
func ErrTokenUnknown(token string) error {
	return errors.New(viaErrorPfx + "unknown token: " + strconv.Quote(token))
}

// ErrFlagTakesNoVal reports a flag that takes no val.
func ErrFlagTakesNoVal(name string) error {
	return errors.New(viaErrorPfx + strconv.Quote(name) + " is a flag and takes no val")
}

// ErrValInvalid reports a val that is not valid for a parameter.
func ErrValInvalid(raw, name string) error {
	return fmt.Errorf(viaErrorPfx+"val %q is not valid for %s", raw, name)
}

// ErrRequiredFlagMissing reports a required flag that is missing.
func ErrRequiredFlagMissing(name string) error {
	return errors.New(viaErrorPfx + "required flag " + strconv.Quote(name) + " is missing")
}

// ErrRequiredArgMissing reports a required arg that is missing.
func ErrRequiredArgMissing(name string) error {
	return errors.New(viaErrorPfx + "required arg " + strconv.Quote(name) + " is missing")
}

// ErrParameterSingleVal reports a parameter that supports only one val.
func ErrParameterSingleVal(name string) error {
	return errors.New(viaErrorPfx + "parameter " + strconv.Quote(name) + " supports only one val")
}

// ErrArgsExclusive reports exclusive args that are all present.
func ErrArgsExclusive(names ...string) error {
	return fmt.Errorf(viaErrorPfx+"exclusive args %s — only one may be present", strings.Join(names, ", "))
}

// ErrEnvValInvalid reports an invalid val from an environment variable.
func ErrEnvValInvalid(val, param, envKey string) error {
	return fmt.Errorf(viaErrorPfx+"invalid val %q for %s (from env %s)", val, param, envKey)
}

// ErrEnvValAmbiguous reports an ambiguous val from an environment variable.
func ErrEnvValAmbiguous(val, param, envKey string, cause error) error {
	return fmt.Errorf(viaErrorPfx+"ambiguous val %q for %s (from env %s): %s", val, param, envKey, cause.Error())
}

// ErrMatchAmbiguous reports an ambiguous match.
func ErrMatchAmbiguous(kind, prefix string, matches ...string) error {
	return fmt.Errorf(viaErrorPfx+"ambiguous %s %q — could be %s", kind, prefix, strings.Join(matches, ", "))
}

// ErrCommandHandlerMissing reports a command with no handler.
func ErrCommandHandlerMissing(command string) error {
	return errors.New(viaErrorPfx + "no handler for command: " + strconv.Quote(command))
}

// ExitCode returns the process exit code for an error.
// nil → 0, a via error (message starts with "via: ") → 2, anything else → 1.
func ExitCode(err error) int {

	if err == nil {
		return 0
	}

	if strings.HasPrefix(err.Error(), viaErrorPfx) {
		return 2
	}

	return 1
}
