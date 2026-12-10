package via

import (
	"errors"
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

	// ErrValueEmpty is returned when a value is empty.
	ErrValueEmpty = errors.New("via: value cannot be empty")

	// ErrUnknownBuiltin is returned when the built-in command is unknown.
	ErrUnknownBuiltin = errors.New("via: unknown built-in command")

	// ErrMissingArgs is returned when no command is specified.
	ErrMissingArgs = errors.New("via: missing args")

	// ErrUnknownCommand is returned when the command is unknown.
	ErrUnknownCommand = errors.New("via: unknown command")
)

// ErrDuplicateCommandVerb reports a duplicate command verb.
func ErrDuplicateCommandVerb(verb string) error {
	return errors.New("via: duplicate command verb: " + strconv.Quote(verb))
}

// ErrDuplicateParameterName reports a duplicate parameter name.
func ErrDuplicateParameterName(name string) error {
	return errors.New("via: duplicate parameter name: " + strconv.Quote(name))
}

// ErrValueContainsComma reports a value that contains a comma.
func ErrValueContainsComma(value string) error {
	return errors.New("via: value cannot contain a comma: " + strconv.Quote(value))
}

// ErrValueDuplicate reports a duplicate value.
func ErrValueDuplicate(value string) error {
	return errors.New("via: duplicate value: " + strconv.Quote(value))
}

// ErrMultipleDefaultCommands reports multiple default commands.
func ErrMultipleDefaultCommands(names ...string) error {
	return errors.New("via: multiple default commands: " + strings.Join(names, ", "))
}

// ErrMultipleDefaultArguments reports multiple default arguments for a command.
func ErrMultipleDefaultArguments(command string, names ...string) error {
	return errors.New("via: " + command + ": multiple default arguments: " + strings.Join(names, ", "))
}

// ErrDefaultArgumentCannotBeFlag reports a default argument that is a flag.
func ErrDefaultArgumentCannotBeFlag(command, name string) error {
	return errors.New("via: " + command + ": default argument " + strconv.Quote(name) + " cannot be a flag")
}

// ErrFlagCannotHaveValues reports a flag that has values.
func ErrFlagCannotHaveValues(command, name string) error {
	return errors.New("via: " + command + ": flag " + strconv.Quote(name) + " cannot have values")
}

// ErrFirstValueIsDefaultRequiresValues reports a parameter with
// first-value-is-default but no values.
func ErrFirstValueIsDefaultRequiresValues(command, name string) error {
	return errors.New("via: " + command + ": parameter " + strconv.Quote(name) + " has first-value-is-default but no values")
}

// ErrUnknownToken reports an unknown token.
func ErrUnknownToken(token string) error {
	return errors.New("via: unknown token: " + strconv.Quote(token))
}

// ErrFlagTakesNoValue reports a flag that takes a value.
func ErrFlagTakesNoValue(name string) error {
	return errors.New("via: " + strconv.Quote(name) + " is a flag and takes no value")
}

// ErrInvalidValue reports a value that is not valid for a parameter.
func ErrInvalidValue(raw, name string) error {
	return errors.New("via: value " + strconv.Quote(raw) + " is not valid for " + name)
}

// ErrRequiredFlagMissing reports a required flag that is missing.
func ErrRequiredFlagMissing(name string) error {
	return errors.New("via: required flag " + strconv.Quote(name) + " is missing")
}

// ErrRequiredArgumentMissing reports a required argument that is missing.
func ErrRequiredArgumentMissing(name string) error {
	return errors.New("via: required argument " + strconv.Quote(name) + " is missing")
}

// ErrSingleValueParameter reports a parameter that supports only one value.
func ErrSingleValueParameter(name string) error {
	return errors.New("via: parameter " + strconv.Quote(name) + " supports only one value")
}

// ErrExclusiveArguments reports exclusive arguments that are all present.
func ErrExclusiveArguments(names ...string) error {
	return errors.New("via: exclusive arguments " + strings.Join(names, ", ") + " — only one may be present")
}

// ErrInvalidEnvValue reports an invalid value from an environment variable.
func ErrInvalidEnvValue(value, param, envKey string) error {
	return errors.New("via: invalid value " + strconv.Quote(value) + " for " + param + " (from env " + envKey + ")")
}

// ErrAmbiguousEnvValue reports an ambiguous value from an environment variable.
func ErrAmbiguousEnvValue(value, param, envKey string, cause error) error {
	return errors.New("via: ambiguous value " + strconv.Quote(value) + " for " + param + " (from env " + envKey + "): " + cause.Error())
}

// ErrAmbiguous reports an ambiguous match.
func ErrAmbiguous(kind, prefix string, matches ...string) error {
	return errors.New("via: ambiguous " + kind + " " + strconv.Quote(prefix) + " — could be " + strings.Join(matches, ", "))
}

// ErrNoHandler reports a command with no handler.
func ErrNoHandler(command string) error {
	return errors.New("via: no handler for command: " + strconv.Quote(command))
}
