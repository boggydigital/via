package via

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	// ErrAppNameEmpty is returned when the app name is empty.
	ErrAppNameEmpty = errors.New("via: app name cannot be empty")

	// ErrCommandVerbEmpty is returned when a command verb is empty.
	ErrCommandVerbEmpty = errors.New("via: command verb cannot be empty")

	// ErrParameterNameEmpty is returned when a parameter name is empty.
	ErrParameterNameEmpty = errors.New("via: parameter name cannot be empty")

	// ErrValEmpty is returned when a val is empty.
	ErrValEmpty = errors.New("via: val cannot be empty")

	// ErrBuiltinUnknown is returned when the built-in command is unknown.
	ErrBuiltinUnknown = errors.New("via: unknown built-in command")

	// ErrArgsMissing is returned when no command is specified.
	ErrArgsMissing = errors.New("via: missing args")

	// ErrCommandUnknown is returned when the command is unknown.
	ErrCommandUnknown = errors.New("via: unknown command")
)

// ErrCommandVerbDuplicate reports a duplicate command verb.
func ErrCommandVerbDuplicate(verb string) error {
	return errors.New("via: duplicate command verb: " + strconv.Quote(verb))
}

// ErrCommandVerbUnknown reports an alias for a verb that is not a known command.
func ErrCommandVerbUnknown(verb string) error {
	return errors.New("via: unknown command: " + strconv.Quote(verb))
}

// ErrAliasEmpty reports an empty alias.
func ErrAliasEmpty() error {
	return errors.New("via: alias cannot be empty")
}

// ErrAliasDuplicate reports a duplicate alias.
func ErrAliasDuplicate(alias string) error {
	return errors.New("via: duplicate alias: " + strconv.Quote(alias))
}

// ErrParameterNameDuplicate reports a duplicate parameter name.
func ErrParameterNameDuplicate(name string) error {
	return errors.New("via: duplicate parameter name: " + strconv.Quote(name))
}

// ErrParameterNameInvalid reports an invalid parameter name.
func ErrParameterNameInvalid(name string) error {
	return fmt.Errorf("via: invalid parameter name %q — must not start with '-' and must not contain whitespace or '='", name)
}

// ErrParameterUnknown reports an unknown parameter.
func ErrParameterUnknown(command, name string) error {
	return fmt.Errorf("via: %s: description for unknown parameter %q", command, name)
}

// ErrValContainsComma reports a val that contains a comma.
func ErrValContainsComma(val string) error {
	return errors.New("via: val cannot contain a comma: " + strconv.Quote(val))
}

// ErrDefaultCommandsMultiple reports multiple default commands.
func ErrDefaultCommandsMultiple(names ...string) error {
	return errors.New("via: multiple default commands: " + strings.Join(names, ", "))
}

// ErrDefaultArgsMultiple reports multiple default args for a command.
func ErrDefaultArgsMultiple(command string, names ...string) error {
	return fmt.Errorf("via: %s: multiple default args: %s", command, strings.Join(names, ", "))
}

// ErrNilOption reports a nil option.
func ErrNilOption(name string) error {
	return fmt.Errorf("via: nil option for parameter %q", name)
}

// ErrFlagTakesNoVals reports a flag combined with values or value-needing options.
func ErrFlagTakesNoVals(name string) error {
	return fmt.Errorf("via: parameter %q: a flag takes no values", name)
}

// ErrFirstValDefaultRequiresVals reports first-val-default without values.
func ErrFirstValDefaultRequiresVals(name string) error {
	return fmt.Errorf("via: parameter %q: OptFirstValDefault needs Values", name)
}

// ErrFirstValDefaultCannotBeRequired reports a parameter that is both
// required and first-val-default.
func ErrFirstValDefaultCannotBeRequired(name string) error {
	return fmt.Errorf("via: parameter %q: a default value is always present", name)
}

// ErrTokenUnknown reports an unknown token.
func ErrTokenUnknown(token string) error {
	return errors.New("via: unknown token: " + strconv.Quote(token))
}

// ErrEntryPointFlagNotFirst reports an entry-point flag that is not the first argument.
func ErrEntryPointFlagNotFirst(flag, appName, command string) error {
	return fmt.Errorf("via: the entry-point flag %q is only valid as the first argument; try '%s help %s'", flag, appName, command)
}

// ErrValInvalid reports a val that is not valid for a parameter.
func ErrValInvalid(raw, name string) error {
	return fmt.Errorf("via: val %q is not valid for %s", raw, name)
}

// ErrRequiredFlagMissing reports a required flag that is missing.
func ErrRequiredFlagMissing(name string) error {
	return errors.New("via: required flag " + strconv.Quote(name) + " is missing")
}

// ErrValMissing reports a named parameter that received no value.
func ErrValMissing(name string) error {
	return errors.New("via: missing value for " + strconv.Quote(name))
}

// ErrRequiredArgMissing reports a required arg that is missing.
func ErrRequiredArgMissing(name string) error {
	return errors.New("via: required arg " + strconv.Quote(name) + " is missing")
}

// ErrParameterSingleVal reports a parameter that supports only one val.
func ErrParameterSingleVal(name string) error {
	return errors.New("via: parameter " + strconv.Quote(name) + " supports only one val")
}

// ErrArgsExclusive reports exclusive args that are all present.
func ErrArgsExclusive(names ...string) error {
	return fmt.Errorf("via: exclusive args %s — only one may be present", strings.Join(names, ", "))
}

// ErrEnvCollision reports two parameters sharing an environment variable.
func ErrEnvCollision(command, a, b, envKey string) error {
	return fmt.Errorf("via: %s: parameters %q and %q share env var %s", command, a, b, envKey)
}

// ErrEnvValInvalid reports an invalid val from an environment variable.
func ErrEnvValInvalid(val, param, envKey string) error {
	return fmt.Errorf("via: invalid val %q for %s (from env %s)", val, param, envKey)
}

// ErrEnvValAmbiguous reports an ambiguous val from an environment variable.
func ErrEnvValAmbiguous(val, param, envKey string, cause error) error {
	return fmt.Errorf("via: ambiguous val %q for %s (from env %s): %s", val, param, envKey, cause.Error())
}

// ErrMatchAmbiguous reports an ambiguous match.
func ErrMatchAmbiguous(kind, prefix string, matches ...string) error {
	return fmt.Errorf("via: ambiguous %s %q — could be %s", kind, prefix, strings.Join(matches, ", "))
}

// ErrCommandHandlerMissing reports a command with no handler.
func ErrCommandHandlerMissing(command string) error {
	return errors.New("via: no handler for command: " + strconv.Quote(command))
}

// viaError wraps a via-package error so ExitCode can tell it apart from a
// handler error.
type viaError struct{ err error }

func (e *viaError) Error() string { return e.err.Error() }

func (e *viaError) Unwrap() error { return e.err }

func newViaError(err error) error { return &viaError{err} }

// ExitCode returns the process exit code for an error.
// nil → 0, a via error → 2, anything else → 1.
func ExitCode(err error) int {

	if err == nil {
		return 0
	}

	var viaErr *viaError

	if errors.As(err, &viaErr) {
		return 2
	}

	return 1
}
