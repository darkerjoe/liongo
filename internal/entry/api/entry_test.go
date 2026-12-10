package api

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestNewRequiresHandlerAndAddr(t *testing.T) {
	if _, err := New(map[string]any{}); err == nil {
		t.Fatal("missing handler should fail")
	}
	if _, err := New(map[string]any{"handler": http.NotFoundHandler()}); err == nil {
		t.Fatal("missing addr should fail")
	}
}

func TestRunShutdown(t *testing.T) {
	entry, err := New(map[string]any{
		"addr":             "127.0.0.1:0",
		"handler":          http.NotFoundHandler(),
		"shutdown_timeout": 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := entry.Run(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
