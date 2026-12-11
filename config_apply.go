// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 集中配置到 Options/RouteTable 的映射
// +----------------------------------------------------------------------
package liongo

import (
	"errors"
	"fmt"
	cfgpkg "github.com/darkerjoe/liongo/internal/config"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"net/http"
	"regexp"
	"strings"
	"time"
)

func applyAppConfig(opts *Options, app cfgpkg.AppConfig) error {
	if opts.Addr == "" && app.Server.Addr != "" {
		opts.Addr = app.Server.Addr
	}
	if opts.MaxBodySize == 0 && app.Server.MaxBodySize > 0 {
		opts.MaxBodySize = app.Server.MaxBodySize
	}
	if err := applyDuration(&opts.ReadTimeout, app.Server.ReadTimeout, "app.server.read_timeout"); err != nil {
		return err
	}
	if err := applyDuration(&opts.WriteTimeout, app.Server.WriteTimeout, "app.server.write_timeout"); err != nil {
		return err
	}
	if err := applyDuration(&opts.IdleTimeout, app.Server.IdleTimeout, "app.server.idle_timeout"); err != nil {
		return err
	}
	if err := applyDuration(&opts.ShutdownTimeout, app.Server.ShutdownTimeout, "app.server.shutdown_timeout"); err != nil {
		return err
	}

	if opts.RequestName == "" {
		opts.RequestName = app.Components.Request
	}
	if opts.ResponseName == "" {
		opts.ResponseName = app.Components.Response
	}
	if opts.RouterName == "" {
		opts.RouterName = app.Components.Router
	}

	if len(opts.Middleware) == 0 && len(app.Middleware) > 0 {
		for _, name := range app.Middleware {
			middleware, ok := opts.Middlewares[name]
			if !ok || middleware == nil {
				return fmt.Errorf("config: middleware %q is not registered", name)
			}
			opts.Middleware = append(opts.Middleware, middleware)
		}
	}
	if opts.Fallback == nil && app.Fallback != "" {
		fallback, ok := opts.Fallbacks[app.Fallback]
		if !ok || fallback == nil {
			return fmt.Errorf("config: fallback %q is not registered", app.Fallback)
		}
		opts.Fallback = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			req, err := NewRequest("api", r, w)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			req.InitRawQuery()
			res, err := NewResponse("text", req, nil)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			fallback(req, res)
		})
	}
	return nil
}

func applyDuration(dst *time.Duration, raw, field string) error {
	if *dst != 0 || raw == "" {
		return nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return fmt.Errorf("config: %s: invalid duration %q: %w", field, raw, err)
	}
	*dst = value
	return nil
}

func prepareRouteTable(opts *Options, routes cfgpkg.RoutesFile) (*RouteTable, error) {
	hasRoutes := routes.HasRoutes()
	table := opts.Table

	if table == nil {
		if !hasRoutes && !opts.APIUseRoute && !opts.CLIUseRoute {
			return nil, errors.New("liongo: Options.Table is required")
		}
		table = NewRouteTable()
		if !hasRoutes {
			table.BuildEmpty()
			return table, nil
		}
	}

	if table.IsBuilt() {
		if hasRoutes {
			return nil, errors.New("liongo: cannot apply routes.json after RouteTable.Builder()")
		}
		return table, nil
	}
	if !hasRoutes {
		return nil, errors.New("liongo: RouteTable must be built before New()")
	}
	if err := applyRoutes(table, routes, opts.Handlers, opts.Targets); err != nil {
		return nil, err
	}
	if err := table.Builder(); err != nil {
		return nil, fmt.Errorf("liongo: build routes: %w", err)
	}
	return table, nil
}

func applyRoutes(table *RouteTable, routes cfgpkg.RoutesFile, handlers, targets map[string]api.Handler) error {
	seen := make(map[string]struct{})
	for _, route := range routes.Routes {
		if err := addConfigRoute(table, "", false, nil, route, handlers, targets, seen); err != nil {
			return err
		}
	}
	for _, group := range routes.Groups {
		for _, route := range group.Routes {
			if err := addConfigRoute(table, group.Prefix, group.HTTPS, group.Domain, route, handlers, targets, seen); err != nil {
				return err
			}
		}
	}
	return nil
}

func addConfigRoute(table *RouteTable, prefix string, groupHTTPS bool, groupDomain []string, spec cfgpkg.RouteSpec, handlers, targets map[string]api.Handler, seen map[string]struct{}) error {
	if strings.TrimSpace(spec.Path) == "" {
		return fmt.Errorf("config: route %q: path is required", spec.ID)
	}
	if strings.TrimSpace(spec.Handler) != "" && strings.TrimSpace(spec.Target) != "" {
		return fmt.Errorf("config: route %q: handler and target cannot both be set", spec.ID)
	}

	var handler api.Handler
	var ok bool
	switch {
	case spec.Handler != "":
		handler, ok = handlers[spec.Handler]
		if !ok {
			handler, ok = table.LookupHandler(spec.Handler)
		}
	case spec.Target != "":
		handler, ok = targets[spec.Target]
	default:
		return fmt.Errorf("config: route %q: handler or target is required", spec.ID)
	}
	if !ok || handler == nil {
		name := spec.Handler
		kind := "handler"
		if spec.Target != "" {
			name = spec.Target
			kind = "target"
		}
		return fmt.Errorf("config: route %q: %s %q is not registered", spec.ID, kind, name)
	}
	if err := validateRegex(spec.Regex); err != nil {
		return fmt.Errorf("config: route %q: %w", spec.ID, err)
	}

	methods := routeMethods(spec.Method)
	path := joinRoutePath(prefix, spec.Path)
	for _, method := range methods {
		key := method + " " + path
		if _, exists := seen[key]; exists {
			return fmt.Errorf("config: duplicate route %s", key)
		}
		seen[key] = struct{}{}
		table.AddRoute(path, method, handler, routeOptions(spec, groupHTTPS, groupDomain))
	}
	return nil
}

func routeMethods(method string) []string {
	method = strings.ToUpper(strings.TrimSpace(method))
	switch method {
	case "":
		return []string{"GET"}
	case "ANY":
		return []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	default:
		return []string{method}
	}
}

func joinRoutePath(prefix, path string) string {
	path = "/" + strings.TrimLeft(strings.TrimSpace(path), "/")
	prefix = strings.Trim(strings.TrimSpace(prefix), "/")
	if prefix == "" {
		return path
	}
	return "/" + prefix + path
}

func routeOptions(spec cfgpkg.RouteSpec, groupHTTPS bool, groupDomain []string) *api.RouteOptions {
	domain := spec.Domain
	if len(domain) == 0 {
		domain = groupDomain
	}
	return &api.RouteOptions{
		ID:      spec.ID,
		Ext:     spec.Ext,
		DenyExt: spec.DenyExt,
		Domain:  domain,
		HTTPS:   spec.HTTPS || groupHTTPS,
		Ajax:    spec.Ajax,
		Pjax:    spec.Pjax,
		JSON:    spec.JSON,
		Header:  spec.Header,
		Regex:   spec.Regex,
		Default: spec.Default,
		Append:  spec.Append,
		Cache:   spec.Cache,
	}
}

func validateRegex(regex map[string]string) error {
	for name, pattern := range regex {
		if _, err := regexp.Compile(pattern); err != nil {
			return fmt.Errorf("invalid regex %q: %w", name, err)
		}
	}
	return nil
}
