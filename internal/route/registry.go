// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package route provides the default transport-neutral Route registry.
// +----------------------------------------------------------------------

// Package route provides the default transport-neutral Route registry.
package route

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/darkerjoe/liongo/v8/core"
)

// Registry is an in-memory RouteRegistry.
type Registry struct {
	mu         sync.RWMutex
	routes     []core.Route
	byProtocol map[string][]core.Route
	unindexed  []core.Route
	names      map[string]bool
}

func New() *Registry {
	return &Registry{names: make(map[string]bool), byProtocol: make(map[string][]core.Route)}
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
	r.rebuildIndexLocked()
	return nil
}

func (r *Registry) rebuildIndexLocked() {
	r.byProtocol = make(map[string][]core.Route)
	r.unindexed = nil
	for _, route := range r.routes {
		provider, ok := route.(core.ProtocolRoute)
		if !ok {
			r.unindexed = append(r.unindexed, route)
			continue
		}
		names := provider.ProtocolNames()
		if len(names) == 0 {
			r.byProtocol[""] = append(r.byProtocol[""], route)
			continue
		}
		for _, protocol := range names {
			r.byProtocol[protocol] = append(r.byProtocol[protocol], route)
		}
	}
}

func (r *Registry) routesFor(protocol string) []core.Route {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if protocol != "" {
		routes := append([]core.Route(nil), r.byProtocol[protocol]...)
		routes = append(routes, r.byProtocol[""]...)
		routes = append(routes, r.unindexed...)
		if len(routes) > 0 {
			sort.SliceStable(routes, func(i, j int) bool {
				return priority(routes[i]) > priority(routes[j])
			})
			return routes
		}
		return nil
	}
	return append([]core.Route(nil), r.routes...)
}

func priority(route core.Route) int {
	if prioritized, ok := route.(core.Prioritized); ok {
		return prioritized.Priority()
	}
	return 0
}

func (r *Registry) Match(ctx context.Context, request core.RouteRequest) (core.RouteMatch, bool, error) {
	routes := r.routesFor(request.Protocol)
	if len(routes) == 0 {
		return core.RouteMatch{}, false, core.ErrRouteNotFound
	}
	for _, route := range routes {
		match, ok, err := route.Match(ctx, request)
		if err != nil {
			return core.RouteMatch{}, false, err
		}
		if ok {
			return match, true, nil
		}
	}
	allowed := make(map[string]bool)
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
		if !matched {
			continue
		}
		if operations, ok := route.(core.OperationRoute); ok {
			for _, operation := range operations.OperationNames() {
				allowed[operation] = true
			}
		}
	}
	if len(allowed) > 0 {
		names := make([]string, 0, len(allowed))
		for name := range allowed {
			names = append(names, name)
		}
		sort.Strings(names)
		return core.RouteMatch{}, false, &core.MethodNotAllowedError{Allowed: names}
	}
	return core.RouteMatch{}, false, core.ErrRouteNotFound
}
