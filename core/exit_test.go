package core

import (
	"errors"
	"testing"
)

func TestExitError(t *testing.T) {
	want := errors.New("boom")
	err := &ExitError{Code: 2, Err: want}
	if err.Error() != "boom" || err.ExitCode() != 2 || !errors.Is(err, want) {
		t.Fatalf("err=%v code=%d", err, err.ExitCode())
	}
}
