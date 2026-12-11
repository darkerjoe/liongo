// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package api provides the built-in HTTP API entry.
// +----------------------------------------------------------------------

// Package api provides the built-in HTTP API entry.
package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/darkerjoe/liongo/core"
)

func init() {
	core.RegisterEntry("api", New)
}

// Options configures the HTTP API entry.
type Options struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	RequestName     string
	UseRoute        bool
	MaxBodySize     int64
	Logger          core.Logger
}

// RouteDispatcher is kept as an alias for compatibility inside this entry.
type RouteDispatcher = core.RouteDispatcher

// Entry is the built-in HTTP API entry.
type Entry struct {
	opts Options
}

// New creates the API entry from an assembly config.
func New(config map[string]any) (core.Entry, error) {
	opts := Options{}
	opts.Addr, _ = config["addr"].(string)
	opts.ReadTimeout, _ = config["read_timeout"].(time.Duration)
	opts.WriteTimeout, _ = config["write_timeout"].(time.Duration)
	opts.IdleTimeout, _ = config["idle_timeout"].(time.Duration)
	opts.ShutdownTimeout, _ = config["shutdown_timeout"].(time.Duration)
	opts.RequestName, _ = config["request_name"].(string)
	if opts.RequestName == "" {
		opts.RequestName = "api"
	}
	opts.UseRoute, _ = config["use_route"].(bool)
	opts.MaxBodySize, _ = config["max_body_size"].(int64)
	opts.Logger, _ = config["logger"].(core.Logger)
	if opts.Addr == "" {
		return nil, errors.New("entry api: addr is required")
	}
	if opts.ShutdownTimeout <= 0 {
		opts.ShutdownTimeout = 10 * time.Second
	}
	return &Entry{opts: opts}, nil
}

func (e *Entry) Name() string { return "api" }

func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
	handler := e.handler(app)
	server := &http.Server{
		Addr:         e.opts.Addr,
		Handler:      handler,
		ReadTimeout:  e.opts.ReadTimeout,
		WriteTimeout: e.opts.WriteTimeout,
		IdleTimeout:  e.opts.IdleTimeout,
	}
	listener, err := net.Listen("tcp", e.opts.Addr)
	if err != nil {
		return fmt.Errorf("entry api: listen %s: %w", e.opts.Addr, err)
	}
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve(listener) }()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), e.opts.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("entry api: shutdown: %w", err)
		}
		return nil
	}
}

func (e *Entry) handler(app core.Dispatcher) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if app == nil {
			http.Error(w, "entry api: dispatcher is nil", http.StatusInternalServerError)
			return
		}
		if e.opts.UseRoute {
			routeApp, ok := app.(RouteDispatcher)
			if !ok {
				http.Error(w, "entry api: route dispatcher is not available", http.StatusInternalServerError)
				return
			}
			ServeRoute(r.Context(), routeApp, w, r, e.opts.MaxBodySize, e.opts.RequestName, e.opts.Logger)
			return
		}
		_, err := app.Dispatch(r.Context(), core.Invocation{
			Entry:  "api",
			Action: "http",
			Attributes: map[string]any{
				"http.request":      r,
				"http.response":     w,
				"http.request_name": e.opts.RequestName,
			},
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
}
