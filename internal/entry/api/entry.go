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
			if e.opts.MaxBodySize > 0 {
				if r.ContentLength > e.opts.MaxBodySize {
					http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
					return
				}
				if r.Body != nil {
					r.Body = http.MaxBytesReader(w, r.Body, e.opts.MaxBodySize)
				}
			}
			routeApp, ok := app.(RouteDispatcher)
			if !ok {
				http.Error(w, "entry api: route dispatcher is not available", http.StatusInternalServerError)
				return
			}
			request, err := (Requester{}).Project(r.Context(), r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if request.Attributes == nil {
				request.Attributes = make(map[string]any)
			}
			request.Attributes["api.request"] = r
			request.Attributes["api.response"] = w
			request.Attributes["api.request_name"] = e.opts.RequestName
			reply, err := routeApp.DispatchRoute(r.Context(), request)
			if err != nil {
				WriteError(w, err)
				return
			}
			if handled, _ := reply.Attr("api.handled"); handled == true {
				return
			}
			if err := (Responder{}).Respond(r.Context(), w, reply); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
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
