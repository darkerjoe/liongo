// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/cli/registry.go
// +----------------------------------------------------------------------

package cli

import (
	"errors"
	"fmt"
	"sync"

	"github.com/darkerjoe/liongo/v8/core"
)

// Registry stores CLI command handlers. CLI commands are intentionally
// separate from HTTP routes.
type Registry struct {
	mu       sync.RWMutex
	commands map[string]core.DispatchHandler
}

func NewRegistry() *Registry {
	return &Registry{commands: make(map[string]core.DispatchHandler)}
}

func (r *Registry) Register(name string, handler core.DispatchHandler) error {
	if name == "" {
		return errors.New("entry cli: command name is required")
	}
	if handler == nil {
		return errors.New("entry cli: command handler is nil")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.commands[name]; exists {
		return fmt.Errorf("entry cli: command %q already registered", name)
	}
	r.commands[name] = handler
	return nil
}

func (r *Registry) Lookup(name string) (core.DispatchHandler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	handler, ok := r.commands[name]
	return handler, ok
}
