package via

import (
	"errors"
	"testing"
)

func TestExitCodeNil(t *testing.T) {

	equalValues(t, ExitCode(nil), 0)
}

func TestExitCodeViaError(t *testing.T) {

	equalValues(t, ExitCode(newViaError(ErrArgsMissing)), 2)

	equalValues(t, ExitCode(newViaError(ErrCommandUnknown)), 2)
}

func TestExitCodePlainError(t *testing.T) {

	equalValues(t, ExitCode(errors.New("boom")), 1)
}
