package via

import (
	"reflect"
	"testing"
)

// equalValues asserts two comparable values are equal.
func equalValues(t *testing.T, v1, v2 any) {

	t.Helper()

	if v1 != v2 {
		t.Errorf("expected equality: %#v, %#v", v1, v2)
	}
}

// deepEqual asserts two values are deeply equal.
func deepEqual(t *testing.T, r1, r2 any) {

	t.Helper()

	if !reflect.DeepEqual(r1, r2) {
		t.Errorf("expected equality: %#v, %#v", r1, r2)
	}
}

// isNil asserts whether a value is nil.
func isNil(t *testing.T, v any, nilExpected bool) {

	t.Helper()

	if v == nil {
		if !nilExpected {
			t.Error("unexpected nil")
		}
		return
	}

	val := reflect.ValueOf(v)

	if val.IsNil() && !nilExpected {
		t.Error("unexpected nil")
	}

	if !val.IsNil() && nilExpected {
		t.Errorf("missing expected nil: %#v", v)
	}
}

// hasError asserts whether an error is present.
func hasError(t *testing.T, err error, errorExpected bool) {

	t.Helper()

	if err != nil && !errorExpected {
		t.Error("unexpected error:", err)
	}

	if err == nil && errorExpected {
		t.Error("missing expected error")
	}
}
