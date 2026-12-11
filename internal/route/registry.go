// Package route provides the default transport-neutral Route registry.
package route

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/darkerjoe/liongo/core"
)

// Registry is an in-memory RouteRegistry.
type Registry struct {
	mu     sync.RWMutex
	routes []core.Route
	names  map[string]bool
}

func New() *Registry {
	return &Registry{names: make(map[string]bool)}
}

func (r *Registry) Register(route core.Route) error {
	if route == nil {
		return errors.New("route: route is nil")
	}
	if route.Name() == "" {
		return errors.New("route: name is required")
	}
	if route.Action() == "" {
		return fmt.Errorf("route %q: action is required", route.Name())
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.names[route.Name()] {
		return fmt.Errorf("route %q already registered", route.Name())
	}
	if keyer, ok := route.(core.BindingKeyer); ok {
		for _, existing := range r.routes {
			other, otherOK := existing.(core.BindingKeyer)
			if !otherOK || priority(existing) != priority(route) {
				continue
			}
			if other.BindingKey() == keyer.BindingKey() {
				return fmt.Errorf("route %q conflicts with %q at priority %d", route.Name(), existing.Name(), priority(route))
			}
		}
	}
	r.names[route.Name()] = true
	r.routes = append(r.routes, route)
	sort.SliceStable(r.routes, func(i, j int) bool {
		return priority(r.routes[i]) > priority(r.routes[j])
	})
	return nil
}

func priority(route core.Route) int {
	if prioritized, ok := route.(core.Prioritized); ok {
		return prioritized.Priority()
	}
	return 0
}

func (r *Registry) Match(ctx context.Context, request core.RouteRequest) (core.RouteMatch, bool, error) {
	r.mu.RLock()
	routes := append([]core.Route(nil), r.routes...)
	r.mu.RUnlock()
	for _, route := range routes {
		match, ok, err := route.Match(ctx, request)
		if err != nil {
			return core.RouteMatch{}, false, err
		}
		if ok {
			return match, true, nil
		}
	}
	for _, route := range routes {
		matcher, ok := route.(interface {
			MatchIgnoringOperation(context.Context, core.RouteRequest) (bool, error)
		})
		if !ok {
			continue
		}
		matched, err := matcher.MatchIgnoringOperation(ctx, request)
		if err != nil {
			return core.RouteMatch{}, false, err
		}
		if matched {
			return core.RouteMatch{}, false, core.ErrMethodNotAllowed
		}
	}
	return core.RouteMatch{}, false, core.ErrRouteNotFound
}
