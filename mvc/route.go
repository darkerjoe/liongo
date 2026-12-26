// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Declarative MVC routes, action specs and middleware
// +----------------------------------------------------------------------
package mvc

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/entry/api"
)

// ActionFunc is the executable controller action used by middleware.
type ActionFunc func(ctx *Context) (any, error)

// ActionMiddleware wraps a controller action. Middleware runs before the
// controller's Before hook? No: it wraps the complete Before/action/After
// invocation so cross-cutting concerns cover all three.
type ActionMiddleware func(next ActionFunc) ActionFunc

// Guard rejects a request before the controller runs. Returning ErrHandled
// means the guard already wrote the response.
type Guard func(ctx *Context) error

// Security provides application-level session, authentication, authorization
// and CSRF extension points without coupling MVC to an identity system.
type Security struct {
	// Session loads the current request session.
	Session      func(ctx *Context) (core.Session, error)
	Authenticate func(ctx *Context) error
	Authorize    func(ctx *Context) error
	CSRF         func(ctx *Context) error
}

// ActionSpec declares constraints and middleware for one controller action.
type ActionSpec struct {
	// Methods limits the HTTP methods allowed for the action. Empty allows all.
	Methods []string
	// ContentTypes limits request Content-Type values. Empty allows all.
	ContentTypes []string
	// Template is the default template name for actions returning plain data.
	Template string
	// Guards run before the action's Before hook.
	Guards []Guard
	// Middleware wraps the action invocation.
	Middleware []ActionMiddleware
}

// Route is a declarative HTTP route targeting a controller action.
type Route struct {
	Name         string
	Methods      []string
	Path         string
	Controller   string
	Action       string
	Template     string
	ContentTypes []string
	Guards       []Guard
	Middleware   []ActionMiddleware
}

type routeMatch struct {
	route   Route
	params  map[string]string
	allowed []string
}

// Route registers a declarative route. Routes are matched in registration
// order before the legacy controller/action path fallback.
func (d *Dispatcher) Route(route Route) *Dispatcher {
	if d == nil {
		panic("mvc: dispatcher is nil")
	}
	if strings.TrimSpace(route.Path) == "" {
		panic("mvc: route path cannot be empty")
	}
	if strings.TrimSpace(route.Controller) == "" || strings.TrimSpace(route.Action) == "" {
		panic("mvc: route controller and action are required")
	}
	if route.Name == "" {
		route.Name = route.Controller + "." + route.Action
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, existing := range d.routes {
		if existing.Name == route.Name {
			panic("mvc: duplicate route: " + route.Name)
		}
	}
	route.Methods = normalizeMethods(route.Methods)
	d.routes = append(d.routes, route)
	return d
}

// Routes returns a copy of the registered routes for diagnostics and docs.
func (d *Dispatcher) Routes() []Route {
	if d == nil {
		return nil
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	routes := make([]Route, len(d.routes))
	copy(routes, d.routes)
	return routes
}

func normalizeMethods(methods []string) []string {
	if len(methods) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(methods))
	out := make([]string, 0, len(methods))
	for _, method := range methods {
		method = strings.ToUpper(strings.TrimSpace(method))
		if method == "" || seen[method] {
			continue
		}
		seen[method] = true
		out = append(out, method)
	}
	return out
}

func methodAllowed(method string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	for _, item := range allowed {
		if strings.EqualFold(item, method) {
			return true
		}
	}
	return false
}

func contentTypeAllowed(header string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(header, ";")[0]))
	if contentType == "" {
		return false
	}
	for _, item := range allowed {
		item = strings.ToLower(strings.TrimSpace(item))
		if item == contentType || item == "*/*" {
			return true
		}
		if strings.HasSuffix(item, "/*") && strings.HasPrefix(contentType, strings.TrimSuffix(item, "*")) {
			return true
		}
	}
	return false
}

func hasBodyMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return true
	}
	return false
}

// serveRoutes attempts to match a declarative route. It returns false when no
// route path matched and the caller should use legacy dispatch.
func (d *Dispatcher) serveRoutes(req api.Request, res api.Response) bool {
	d.mu.RLock()
	routes := append([]Route(nil), d.routes...)
	d.mu.RUnlock()
	if len(routes) == 0 {
		return false
	}
	requestPath := stripRequestSuffix(req)
	method := req.Method()
	pathMatched := false
	contentTypeRejected := false
	allowedMethods := make([]string, 0)
	for _, route := range routes {
		params, ok := matchRoutePath(route.Path, requestPath)
		if !ok {
			continue
		}
		pathMatched = true
		if !methodAllowed(method, route.Methods) {
			allowedMethods = append(allowedMethods, route.Methods...)
			continue
		}
		if len(route.ContentTypes) > 0 && hasBodyMethod(method) && !contentTypeAllowed(req.HR().Header.Get("Content-Type"), route.ContentTypes) {
			contentTypeRejected = true
			continue
		}
		req.SetParams(params)
		ctx := &Context{Request: req, Response: res, Args: routeArgs(route.Path, params)}
		d.dispatchAction(req, res, ctx, strings.ToLower(route.Controller), strings.ToLower(route.Action), &route)
		return true
	}
	if pathMatched {
		if contentTypeRejected {
			d.fail(req, res, http.StatusUnsupportedMediaType, nil)
			return true
		}
		if len(allowedMethods) > 0 {
			allowedMethods = normalizeMethods(allowedMethods)
			res.SetHeaders("Allow", strings.Join(allowedMethods, ", "))
			d.fail(req, res, http.StatusMethodNotAllowed, nil)
			return true
		}
	}
	return false
}

func stripRequestSuffix(req api.Request) string {
	path := req.Path()
	if suffix := req.UrlSuffix(); suffix != "" {
		path = strings.TrimSuffix(path, "."+suffix)
	}
	if path == "" {
		return "/"
	}
	return path
}

func routeArgs(pattern string, params map[string]string) []string {
	args := make([]string, 0, len(params))
	for _, part := range strings.Split(strings.Trim(pattern, "/"), "/") {
		if !strings.HasPrefix(part, "{") || !strings.HasSuffix(part, "}") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(part, "{"), "}")
		name = strings.TrimSuffix(name, "...")
		if value, ok := params[name]; ok {
			args = append(args, value)
		}
	}
	return args
}

// matchRoutePath matches a registered route pattern. {name} matches one
// segment; {name...} matches the remaining path.
func matchRoutePath(pattern, requestPath string) (map[string]string, bool) {
	pattern = strings.Trim(pattern, "/")
	requestPath = strings.Trim(requestPath, "/")
	if pattern == "" && requestPath == "" {
		return map[string]string{}, true
	}
	patternParts := strings.Split(pattern, "/")
	pathParts := strings.Split(requestPath, "/")
	params := make(map[string]string)
	for index, part := range patternParts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			name := strings.TrimSuffix(strings.TrimPrefix(part, "{"), "}")
			if strings.HasSuffix(name, "...") {
				name = strings.TrimSuffix(name, "...")
				if name == "" {
					return nil, false
				}
				params[name] = strings.Join(pathParts[index:], "/")
				return params, true
			}
			if index >= len(pathParts) {
				return nil, false
			}
			params[name] = pathParts[index]
			continue
		}
		if index >= len(pathParts) || pathParts[index] != part {
			return nil, false
		}
	}
	if len(pathParts) != len(patternParts) {
		return nil, false
	}
	return params, true
}

func combineSpecs(specs ...*ActionSpec) ActionSpec {
	var result ActionSpec
	for _, spec := range specs {
		if spec == nil {
			continue
		}
		if len(result.Methods) == 0 && len(spec.Methods) > 0 {
			result.Methods = append([]string(nil), spec.Methods...)
		}
		if len(result.ContentTypes) == 0 && len(spec.ContentTypes) > 0 {
			result.ContentTypes = append([]string(nil), spec.ContentTypes...)
		}
		if result.Template == "" {
			result.Template = spec.Template
		}
		result.Guards = append(result.Guards, spec.Guards...)
		result.Middleware = append(result.Middleware, spec.Middleware...)
	}
	return result
}

func routeSpec(route *Route) *ActionSpec {
	if route == nil {
		return nil
	}
	return &ActionSpec{
		Methods: route.Methods, ContentTypes: route.ContentTypes,
		Template: route.Template, Guards: route.Guards, Middleware: route.Middleware,
	}
}

func mergeRouteActionSpec(route *Route, action ActionSpec) ActionSpec {
	if route == nil {
		return action
	}
	routePart := routeSpec(route)
	// Route-level constraints take precedence while guards and middleware are
	// accumulated from both levels.
	merged := combineSpecs(routePart, &action)
	if len(routePart.Methods) > 0 {
		merged.Methods = append([]string(nil), routePart.Methods...)
	}
	if len(routePart.ContentTypes) > 0 {
		merged.ContentTypes = append([]string(nil), routePart.ContentTypes...)
	}
	if routePart.Template != "" {
		merged.Template = routePart.Template
	}
	return merged
}

func (s ActionSpec) String() string {
	return fmt.Sprintf("methods=%v content_types=%v template=%q", s.Methods, s.ContentTypes, s.Template)
}
