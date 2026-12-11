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
	"fmt"
	cfgpkg "github.com/darkerjoe/liongo/internal/config"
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
		opts.Fallback = fallback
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
