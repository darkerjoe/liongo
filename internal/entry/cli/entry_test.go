package cli

import (
	"context"
	"errors"
	"testing"
)

func TestNewRequiresRun(t *testing.T) {
	if _, err := New(map[string]any{}); err == nil {
		t.Fatal("missing run should fail")
	}
}

func TestRun(t *testing.T) {
	called := false
	entry, err := New(map[string]any{
		"run": func(context.Context) error {
			called = true
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := entry.Run(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("run was not called")
	}
}

func TestRunError(t *testing.T) {
	want := errors.New("boom")
	entry, err := New(map[string]any{
		"run": func(context.Context) error { return want },
	})
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(entry.Run(context.Background(), nil), want) {
		t.Fatal("error was not propagated")
	}
}
