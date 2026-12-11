package via

import (
	"errors"
	"testing"

	"github.com/boggydigital/testo"
)

func TestExitCodeNil(t *testing.T) {

	testo.EqualValues(t, ExitCode(nil), 0)
}

func TestExitCodeViaError(t *testing.T) {

	testo.EqualValues(t, ExitCode(ErrArgsMissing), 2)

	testo.EqualValues(t, ExitCode(ErrCommandUnknown), 2)
}

func TestExitCodePlainError(t *testing.T) {

	testo.EqualValues(t, ExitCode(errors.New("boom")), 1)
}
