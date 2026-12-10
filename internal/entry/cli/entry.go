// Package cli provides the built-in one-shot CLI entry.
package cli

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
)

func init() {
	core.RegisterEntry("cli", New)
}

// Options configures the CLI entry.
type Options struct {
	Run func(context.Context) error
}

// Entry is the built-in one-shot CLI entry.
type Entry struct {
	opts Options
}

// New creates the CLI entry from an assembly config.
func New(config map[string]any) (core.Entry, error) {
	opts := Options{}
	opts.Run, _ = config["run"].(func(context.Context) error)
	if opts.Run == nil {
		return nil, errors.New("entry cli: run is required")
	}
	return &Entry{opts: opts}, nil
}

func (e *Entry) Name() string { return "cli" }

func (e *Entry) Run(ctx context.Context, _ core.Dispatcher) error {
	return e.opts.Run(ctx)
}
