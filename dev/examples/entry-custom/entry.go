// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package entrycustom demonstrates an external Entry that only imports core.
// +----------------------------------------------------------------------

// Package entrycustom demonstrates an external Entry that only imports core.
//
// It intentionally does not import the liongo root package or internal/**.
package entrycustom

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/v8/core"
)

func init() {
	core.RegisterEntry("example-entry", New)
}

// Options configures the example transport.
type Options struct {
	Action string
}

// Entry is a minimal external entry driver.
type Entry struct {
	opts Options
}

// New creates the example entry.
func New(config map[string]any) (core.Entry, error) {
	action, _ := config["action"].(string)
	if action == "" {
		return nil, errors.New("entry example: action is required")
	}
	return &Entry{opts: Options{Action: action}}, nil
}

func (e *Entry) Name() string { return "example-entry" }

// Run demonstrates a transport loop: build Invocation, dispatch, map Reply.
func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
	reply, err := app.Dispatch(ctx, core.Invocation{
		Entry:  e.Name(),
		Action: e.opts.Action,
		Attributes: map[string]any{
			"example.transport": "in-process",
		},
	})
	if err != nil {
		return err
	}
	if reply.Error != nil {
		return reply.Error
	}
	return nil
}
