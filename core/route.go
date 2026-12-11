// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：core/route.go
// +----------------------------------------------------------------------

package core

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	// ErrRouteNotFound means no Route matched the request.
	ErrRouteNotFound = errors.New("route not found")
	// ErrMethodNotAllowed means the target matched but the operation did not.
	ErrMethodNotAllowed = errors.New("route method not allowed")
)

// MethodNotAllowedError carries the operations allowed for a matched target.
type MethodNotAllowedError struct {
	Allowed []string
}

func (e *MethodNotAllowedError) Error() string { return ErrMethodNotAllowed.Error() }
func (e *MethodNotAllowedError) Unwrap() error { return ErrMethodNotAllowed }

// RouteRequest is the transport-neutral input to a Route.
type RouteRequest struct {
	Entry      string
	Authority  string
	Protocol   string
	Operation  string
	Target     string
	Format     string
	Payload    any
	Metadata   map[string][]string
	Params     map[string]string
	Attributes map[string]any
}

// RouteMatch is the result of a successful Route match.
type RouteMatch struct {
	Route  Route
	Params map[string]string
}

// Guard runs after Route matching and before Action execution.
type Guard interface {
	Check(ctx context.Context, request RouteRequest, match RouteMatch) error
}

// ContextGuard can enrich the context for downstream Actions.
type ContextGuard interface {
	CheckContext(ctx context.Context, request RouteRequest, match RouteMatch) (context.Context, error)
}

// Route matches a transport-neutral request and names the Action to execute.
type Route interface {
	Name() string
	Action() string
	Match(ctx context.Context, request RouteRequest) (RouteMatch, bool, error)
	Guards() []Guard
}

// Projector maps a transport request to RouteRequest.
type Projector interface {
	Project(ctx context.Context, raw any) (RouteRequest, error)
}

// Prioritized is an optional Route priority; higher wins.
type Prioritized interface {
	Priority() int
}

// BindingKeyer is an optional exact-binding identity used for conflict checks.
type BindingKeyer interface {
	BindingKey() string
}

// ProtocolRoute exposes the protocols a Route can serve.
type ProtocolRoute interface {
	ProtocolNames() []string
}

// OperationRoute exposes the operations a Route accepts.
type OperationRoute interface {
	OperationNames() []string
}

// RouteRegistry stores and matches Routes.
type RouteRegistry interface {
	Register(route Route) error
	Match(ctx context.Context, request RouteRequest) (RouteMatch, bool, error)
}

// RouteDispatcher executes a RouteRequest through the Route pipeline.
type RouteDispatcher interface {
	DispatchRoute(ctx context.Context, request RouteRequest) (Reply, error)
}

// RouteSpec is the default Route implementation.
type RouteSpec struct {
	RouteName     string
	ActionName    string
	Authority     []string
	Protocols     []string
	Operations    []string
	Target        string
	Formats       []string
	DenyFormats   []string
	Metadata      map[string]string
	Attributes    map[string]string
	Regex         map[string]string
	Defaults      map[string]string
	Append        map[string]string
	RouteGuards   []Guard
	RoutePriority int
}

func (r *RouteSpec) Name() string    { return r.RouteName }
func (r *RouteSpec) Action() string  { return r.ActionName }
func (r *RouteSpec) Guards() []Guard { return r.RouteGuards }
func (r *RouteSpec) Priority() int   { return r.RoutePriority }

// ProtocolNames implements ProtocolRoute.
func (r *RouteSpec) ProtocolNames() []string {
	if r == nil || len(r.Protocols) == 0 {
		return nil
	}
	return r.Protocols
}

// OperationNames implements OperationRoute.
func (r *RouteSpec) OperationNames() []string {
	if r == nil || len(r.Operations) == 0 {
		return nil
	}
	return r.Operations
}

// BindingKey returns a canonical key for exact binding conflict checks.
func (r *RouteSpec) BindingKey() string {
	if r == nil {
		return ""
	}
	return strings.Join([]string{
		sortedJoin(r.Authority),
		sortedJoin(r.Protocols),
		sortedJoin(r.Operations),
		r.Target,
		sortedJoin(r.Formats),
		sortedJoin(r.DenyFormats),
		metadataKey(r.Metadata),
		metadataKey(r.Attributes),
		metadataKey(r.Regex),
		metadataKey(r.Defaults),
		metadataKey(r.Append),
	}, "|")
}

func sortedJoin(values []string) string {
	if len(values) == 0 {
		return ""
	}
	copyValues := append([]string(nil), values...)
	sort.Strings(copyValues)
	return strings.Join(copyValues, ",")
}

func metadataKey(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values[key])
	}
	return strings.Join(parts, ";")
}

func (r *RouteSpec) Match(ctx context.Context, request RouteRequest) (RouteMatch, bool, error) {
	return r.match(ctx, request, true)
}

// MatchIgnoringOperation reports whether everything except Operation matches.
func (r *RouteSpec) MatchIgnoringOperation(ctx context.Context, request RouteRequest) (bool, error) {
	_, ok, err := r.match(ctx, request, false)
	return ok, err
}

func (r *RouteSpec) match(_ context.Context, request RouteRequest, checkOperation bool) (RouteMatch, bool, error) {
	if r == nil || r.RouteName == "" || r.ActionName == "" {
		return RouteMatch{}, false, fmt.Errorf("route: name/action is required")
	}
	if !matchValue(r.Authority, request.Authority) ||
		!matchValue(r.Protocols, request.Protocol) ||
		(checkOperation && !matchValue(r.Operations, request.Operation)) ||
		!matchFormat(r.Formats, r.DenyFormats, request.Format) {
		return RouteMatch{}, false, nil
	}
	for key, want := range r.Metadata {
		if !containsValue(request.Metadata[key], want) {
			return RouteMatch{}, false, nil
		}
	}
	for key, want := range r.Attributes {
		if fmt.Sprint(request.Attributes[key]) != want {
			return RouteMatch{}, false, nil
		}
	}
	params, ok := matchTarget(r.Target, request.Target)
	if !ok {
		return RouteMatch{}, false, nil
	}
	merged := make(map[string]string, len(request.Params)+len(params))
	for key, value := range request.Params {
		merged[key] = value
	}
	for key, value := range params {
		merged[key] = value
	}
	for key, value := range r.Defaults {
		if _, ok := merged[key]; !ok {
			merged[key] = value
		}
	}
	for key, value := range r.Append {
		merged[key] = value
	}
	for key, pattern := range r.Regex {
		matched, err := regexp.MatchString(pattern, merged[key])
		if err != nil {
			return RouteMatch{}, false, fmt.Errorf("route %q: invalid regex for %s: %w", r.RouteName, key, err)
		}
		if !matched {
			return RouteMatch{}, false, nil
		}
	}
	return RouteMatch{Route: r, Params: merged}, true, nil
}

func matchValue(values []string, actual string) bool {
	if len(values) == 0 {
		return true
	}
	for _, value := range values {
		if value == "*" || value == actual {
			return true
		}
	}
	return false
}

func matchFormat(allow, deny []string, actual string) bool {
	for _, value := range deny {
		if value == "*" || value == actual {
			return false
		}
	}
	return matchValue(allow, actual)
}

func containsValue(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func matchTarget(pattern, actual string) (map[string]string, bool) {
	if pattern == "" {
		return map[string]string{}, true
	}
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	actualParts := strings.Split(strings.Trim(actual, "/"), "/")
	params := make(map[string]string)
	for i, part := range patternParts {
		if part == "**" {
			params["**"] = strings.Join(actualParts[i:], "/")
			return params, true
		}
		if i >= len(actualParts) {
			return nil, false
		}
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") && len(part) > 2 {
			params[part[1:len(part)-1]] = actualParts[i]
			continue
		}
		if part == "*" {
			continue
		}
		if part != actualParts[i] {
			return nil, false
		}
	}
	if len(patternParts) != len(actualParts) {
		return nil, false
	}
	return params, true
}
