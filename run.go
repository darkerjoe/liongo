// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: gzxuchao@163.com
// +----------------------------------------------------------------------
// | Description: 应用入口 Runner（Entry 兼容门面）
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"errors"
	"net/http"

	"github.com/darkerjoe/liongo/core"
	_ "github.com/darkerjoe/liongo/internal/entry/api"
	_ "github.com/darkerjoe/liongo/internal/entry/cli"
)

// Runner 绑定一个 Entry；保留为兼容门面。
type Runner struct {
	app         *App
	entry       core.Entry
	requestName string
	httpHandler http.Handler
	err         error
}

// API 返回 HTTP 入口；driver 默认 api，可用 Options.RequestName 覆盖 request driver。
func (a *App) API() *Runner {
	requestName := a.opts.RequestName
	if requestName == "" {
		requestName = "api"
	}
	return a.entryRunner("api", requestName)
}

// CLI 返回 CLI 入口；每次 Run 处理一次命令行请求。
func (a *App) CLI() *Runner {
	return a.entryRunner("cli", "")
}

// Request 返回 HTTP 入口，但使用自定义 request driver（兼容旧 API）。
func (a *App) Request(name string) *Runner {
	return a.entryRunner("api", name)
}

// Entry 返回自定义入口驱动。
func (a *App) Entry(name string) *Runner {
	return a.entryRunner(name, name)
}

func (a *App) entryRunner(entryName, requestName string) *Runner {
	config := a.entryConfig(entryName, requestName)
	entry, err := core.NewEntry(entryName, config)
	runner := &Runner{app: a, entry: entry, requestName: requestName, err: err}
	if entryName == "api" && requestName != "" {
		runner.httpHandler = a.handlerFor(requestName)
	}
	return runner
}

func (a *App) entryConfig(entryName, requestName string) map[string]any {
	switch entryName {
	case "api":
		return map[string]any{
			"addr":             a.opts.Addr,
			"read_timeout":     a.opts.ReadTimeout,
			"write_timeout":    a.opts.WriteTimeout,
			"idle_timeout":     a.opts.IdleTimeout,
			"shutdown_timeout": a.opts.ShutdownTimeout,
			"handler":          a.handlerFor(requestName),
		}
	case "cli":
		return map[string]any{
			"run": func(context.Context) error { return a.runCLIRequest() },
		}
	default:
		if configured, ok := a.opts.Entries[entryName]; ok {
			return configured
		}
		return nil
	}
}

// Handler 返回该入口的 HTTP handler；非 HTTP 入口返回 nil。
func (r *Runner) Handler() http.Handler {
	if r == nil || r.httpHandler == nil {
		return nil
	}
	return r.httpHandler
}

// Run 运行入口。
func (r *Runner) Run(ctx context.Context) error {
	if r == nil || r.app == nil {
		return errors.New("liongo: runner is nil")
	}
	if r.err != nil {
		return r.err
	}
	defer func() { _ = r.app.Close() }()
	return r.entry.Run(ctx, appDispatcher{app: r.app})
}

type appDispatcher struct {
	app *App
}

func (d appDispatcher) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, errors.New("liongo: dispatch is not implemented for this entry yet")
}

func (a *App) runCLIRequest() error {
	req, err := NewRequest("cli", nil, nil)
	if err != nil {
		return err
	}
	req.InitRawQuery()
	router, err := NewRouterWithTable(a.opts.Table, req)
	if err != nil {
		return err
	}
	handler, _, ok := router.Dispatch()
	if !ok || handler == nil {
		return errors.New("liongo: cli route not found")
	}
	res, err := NewResponse(a.opts.ResponseName, req, nil)
	if err != nil {
		return err
	}
	handler(req, res)
	return nil
}
