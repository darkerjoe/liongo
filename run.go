// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 应用入口 Runner（Entry 兼容门面）
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/darkerjoe/liongo/v8/core"
	_ "github.com/darkerjoe/liongo/v8/internal/entry/api"
	entrycli "github.com/darkerjoe/liongo/v8/internal/entry/cli"
	_ "github.com/darkerjoe/liongo/v8/internal/entry/grpc"
	_ "github.com/darkerjoe/liongo/v8/internal/entry/mq"
	_ "github.com/darkerjoe/liongo/v8/mcp/server"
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
	requestName := "api"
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
	if entryName == "api" {
		runner.httpHandler = a.Handler()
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
			"request_name":     requestName,
			"use_route":        a.opts.APIUseRoute,
			"max_body_size":    a.opts.MaxBodySize,
			"logger":           a.opts.Logger,
			"fallback":         a.opts.Fallback,
		}
	case "cli":
		return map[string]any{
			"commands":  a.commands,
			"legacy":    func(context.Context) error { return a.runCLIRequest() },
			"use_route": a.opts.CLIUseRoute,
		}
	default:
		if configured, ok := a.opts.Entries[entryName]; ok {
			if entryName == "mq" && len(a.opts.Bindings) > 0 {
				if _, exists := configured["use_route"]; !exists {
					configured["use_route"] = true
				}
			}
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
	return r.entry.Run(ctx, r.app)
}

func (a *App) runCLIRequest() error {
	projected, err := (entrycli.Requester{}).Project(context.Background(), os.Args[1:])
	if err != nil {
		return err
	}
	_, err = a.DispatchRoute(context.Background(), projected)
	return err
}
