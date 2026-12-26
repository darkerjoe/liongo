// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Read-model registration and consistency metadata
// +----------------------------------------------------------------------
package readmodel

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/darkerjoe/liongo/ddd/application/projection"
)

// Consistency describes when a read model is updated relative to a command.
type Consistency string

const (
	// Synchronous means Repository.Save updates the read model in the same
	// transaction as the aggregate and event stream.
	Synchronous Consistency = "sync"
	// Asynchronous means a Projector updates the read model after commit.
	Asynchronous Consistency = "async"
)

// Registration describes one application read model.
type Registration struct {
	Projection  projection.Projection
	Consistency Consistency
}

// Registry stores read-model registrations. It does not start projectors; it
// is metadata for application bootstrap, health checks and documentation.
type Registry struct {
	mu    sync.RWMutex
	items map[string]Registration
}

// NewRegistry creates an empty read-model registry.
func NewRegistry() *Registry {
	return &Registry{items: make(map[string]Registration)}
}

// Register adds one read model.
func (r *Registry) Register(registration Registration) error {
	if r == nil {
		return errors.New("readmodel: registry is nil")
	}
	if registration.Projection == nil {
		return errors.New("readmodel: projection is nil")
	}
	name := strings.TrimSpace(registration.Projection.Name())
	if name == "" {
		return errors.New("readmodel: projection name is empty")
	}
	if registration.Consistency != Synchronous && registration.Consistency != Asynchronous {
		return fmt.Errorf("readmodel: invalid consistency %q", registration.Consistency)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.items[name]; exists {
		return fmt.Errorf("readmodel: duplicate %s", name)
	}
	r.items[name] = registration
	return nil
}

// Get returns a read model by projection name.
func (r *Registry) Get(name string) (Registration, bool) {
	if r == nil {
		return Registration{}, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[name]
	return item, ok
}

// All returns a snapshot of registered read models.
func (r *Registry) All() []Registration {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Registration, 0, len(r.items))
	for _, item := range r.items {
		out = append(out, item)
	}
	return out
}
