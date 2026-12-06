// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: gzxuchao@163.com
// +----------------------------------------------------------------------
// | Description: 应用入口 Runner（API / CLI / 自定义 request driver）
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
)

// Runner 绑定一个 request driver 的入口。
type Runner struct {
	app    *App
	driver string
}

// API 返回 HTTP 入口；driver 默认 api，可用 Options.RequestName 覆盖。
func (a *App) API() *Runner {
	driver := a.opts.RequestName
	if driver == "" {
		driver = "api"
	}
	return &Runner{app: a, driver: driver}
}

// CLI 返回 CLI 入口；每次 Run 处理一次命令行请求。
func (a *App) CLI() *Runner {
	return &Runner{app: a, driver: "cli"}
}

// Request 返回自定义 request driver 入口。
func (a *App) Request(name string) *Runner {
	return &Runner{app: a, driver: name}
}

// Handler 返回该入口的 http.Handler；CLI 入口没有 HTTP handler。
func (r *Runner) Handler() http.Handler {
	if r == nil || r.app == nil || r.driver == "cli" {
		return nil
	}
	return r.app.handlerFor(r.driver)
}

// Run 运行入口。API/自定义驱动启动 HTTP 服务；CLI 执行一次请求。
func (r *Runner) Run(ctx context.Context) error {
	if r == nil || r.app == nil {
		return errors.New("liongo: runner is nil")
	}
	if r.driver == "" {
		return errors.New("liongo: request driver is empty")
	}
	if r.driver == "cli" {
		return r.runCLI()
	}
	return r.runHTTP(ctx)
}

func (r *Runner) runHTTP(ctx context.Context) error {
	if r.driver == "cli" {
		return errors.New("liongo: cli driver requires app.CLI()")
	}
	app := r.app
	defer func() { _ = app.Close() }()

	server := &http.Server{
		Addr:         app.opts.Addr,
		Handler:      app.handlerFor(r.driver),
		ReadTimeout:  app.opts.ReadTimeout,
		WriteTimeout: app.opts.WriteTimeout,
		IdleTimeout:  app.opts.IdleTimeout,
	}
	ln, err := net.Listen("tcp", app.opts.Addr)
	if err != nil {
		return fmt.Errorf("liongo: listen %s: %w", app.opts.Addr, err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(ln)
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), app.opts.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("liongo: shutdown: %w", err)
		}
		return nil
	}
}

func (r *Runner) runCLI() error {
	app := r.app
	defer func() { _ = app.Close() }()

	req, err := NewRequest("cli", nil, nil)
	if err != nil {
		return fmt.Errorf("liongo: new cli request: %w", err)
	}
	req.InitRawQuery()

	router, err := NewRouterWithTable(app.opts.Table, req)
	if err != nil {
		return fmt.Errorf("liongo: new cli router: %w", err)
	}
	handler, _, ok := router.Dispatch()
	if !ok || handler == nil {
		return errors.New("liongo: cli route not found")
	}

	res, err := NewResponse(app.opts.ResponseName, req, nil)
	if err != nil {
		return fmt.Errorf("liongo: new cli response: %w", err)
	}
	handler(req, res)
	return nil
}
