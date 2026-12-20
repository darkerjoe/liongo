// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：dispatch.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/dispatch"
)

var _ core.Dispatcher = (*App)(nil)

// Dispatch 把 Invocation 交给统一 Dispatcher。
func (a *App) Dispatch(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
	if a == nil || a.dispatcher == nil {
		return core.Reply{}, errors.New("liongo: dispatcher is nil")
	}
	if invocation.Entry != "api" && invocation.Entry != "cli" {
		return a.dispatchGeneric(ctx, invocation)
	}
	if invocation.Entry == "cli" {
		var err error
		ctx, invocation, err = a.authorizeInvocation(ctx, invocation)
		if err != nil {
			return core.Reply{}, err
		}
		command := invocation.StringAttr("cli.command")
		handler, ok := a.commands.Lookup(command)
		if !ok {
			return core.Reply{}, fmt.Errorf("liongo: cli command %q not found", command)
		}
		return handler(ctx, invocation)
	}
	if invocation.Entry == "api" {
		request, ok := invocation.Attr("http.request")
		if !ok {
			return core.Reply{}, errors.New("liongo: api invocation requires http.request")
		}
		writer, ok := invocation.Attr("http.response")
		if !ok {
			return core.Reply{}, errors.New("liongo: api invocation requires http.response")
		}
		httpRequest, ok := request.(*http.Request)
		if !ok {
			return core.Reply{}, errors.New("liongo: http.request has invalid type")
		}
		httpWriter, ok := writer.(http.ResponseWriter)
		if !ok {
			return core.Reply{}, errors.New("liongo: http.response has invalid type")
		}
		a.RouteHandler().ServeHTTP(httpWriter, httpRequest)
		return core.Reply{}, nil
	}
	return a.dispatcher.Dispatch(ctx, invocation)
}

func (a *App) dispatchGeneric(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
	var err error
	ctx, invocation, err = a.authorizeInvocation(ctx, invocation)
	if err != nil {
		return core.Reply{}, err
	}
	start := time.Now()
	reply, err := a.dispatcher.Dispatch(ctx, invocation)
	if a.opts.Metrics != nil {
		tags := map[string]string{"entry": invocation.Entry, "action": invocation.Action}
		a.opts.Metrics.Counter("liongo_dispatch_requests_total", 1, tags)
		a.opts.Metrics.Histogram("liongo_dispatch_duration_seconds", time.Since(start).Seconds(), tags)
		if err != nil {
			a.opts.Metrics.Counter("liongo_dispatch_errors_total", 1, tags)
		}
	}
	return reply, err
}

// RegisterCommand 注册 CLI 命令；CLI 命令与 HTTP 路由分离。
func (a *App) RegisterCommand(name string, handler core.DispatchHandler) error {
	if a == nil || a.commands == nil {
		return errors.New("liongo: cli command registry is nil")
	}
	return a.commands.Register(name, handler)
}

// RegisterAction 注册传输无关的 Action handler。
func (a *App) RegisterAction(action string, handler core.DispatchHandler) error {
	if a == nil || a.dispatcher == nil {
		return errors.New("liongo: dispatcher is nil")
	}
	registry, ok := a.dispatcher.(*dispatch.Registry)
	if !ok {
		return fmt.Errorf("liongo: custom dispatcher does not support action registration")
	}
	return registry.Register(action, handler)
}
