package via

import (
	"errors"
	"net/url"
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

func TestExitCodeHandlerViaPrefixedErrorIsExitOne(t *testing.T) {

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
