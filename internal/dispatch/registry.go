// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package dispatch provides the default transport-neutral action dispatcher.
// +----------------------------------------------------------------------

// Package dispatch provides the default transport-neutral action dispatcher.
package dispatch

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/darkerjoe/liongo/v8/core"
)

// ErrActionNotFound reports an unregistered action.
var ErrActionNotFound = errors.New("dispatch: action not found")

// Registry is the default core.Dispatcher implementation.
type Registry struct {
	mu       sync.RWMutex
	handlers map[string]core.DispatchHandler
}

// New creates an empty dispatcher registry.
func New() *Registry {
	return &Registry{handlers: make(map[string]core.DispatchHandler)}
}

// Register registers a handler for an action.
func (r *Registry) Register(action string, handler core.DispatchHandler) error {
	if action == "" {
		return errors.New("dispatch: action is required")
	}
	if handler == nil {
		return errors.New("dispatch: handler is nil")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.handlers[action]; exists {
		return fmt.Errorf("dispatch: action %q already registered", action)
	}
	r.handlers[action] = handler
	return nil
}

// Dispatch implements core.Dispatcher.
func (r *Registry) Dispatch(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
	r.mu.RLock()
	handler, ok := r.handlers[invocation.Action]
	r.mu.RUnlock()
	if !ok {
		return core.Reply{}, fmt.Errorf("%w: %s", ErrActionNotFound, invocation.Action)
	}
	return handler(ctx, invocation)
}
