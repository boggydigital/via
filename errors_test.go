package via

import (
	"errors"
	"net/url"
	"testing"
)

func TestViaErrorUnwrap(t *testing.T) {

	t.Parallel()

	err := newViaError(ErrArgsMissing)

	equalValues(t, err.(*viaError).Unwrap(), ErrArgsMissing)
}

func TestExitCodeNil(t *testing.T) {

	t.Parallel()

	equalValues(t, ExitCode(nil), 0)
}

func TestExitCodeViaError(t *testing.T) {

	t.Parallel()

	equalValues(t, ExitCode(newViaError(ErrArgsMissing)), 2)

	equalValues(t, ExitCode(newViaError(ErrCommandUnknown)), 2)
}

func TestExitCodePlainError(t *testing.T) {

	t.Parallel()

	equalValues(t, ExitCode(errors.New("boom")), 1)
}

func TestExitCodeHandlerViaPrefixedErrorIsExitOne(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.Cmd("cleanup", func(u *url.URL) error {
		return errors.New("via: handler said something")
	})

	err := s.Serve([]string{"cleanup"})

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	equalValues(t, ExitCode(err), 1)
}
