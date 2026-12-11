// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Entry：stdio 与 Streamable HTTP
// +----------------------------------------------------------------------
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/darkerjoe/liongo/core"
)

func init() {
	core.RegisterEntry("mcp", New)
}

// Options configures the MCP entry.
type Options struct {
	Transport     string
	Addr          string
	ServerName    string
	ServerVersion string
}

// Entry is the built-in MCP server entry.
type Entry struct {
	opts Options
}

func New(config map[string]any) (core.Entry, error) {
	opts := Options{Transport: "stdio", Addr: ":8090", ServerName: "liongo", ServerVersion: "1.0.0"}
	if value, ok := config["transport"].(string); ok && value != "" {
		opts.Transport = value
	}
	if value, ok := config["addr"].(string); ok && value != "" {
		opts.Addr = value
	}
	if value, ok := config["server_name"].(string); ok && value != "" {
		opts.ServerName = value
	}
	if value, ok := config["server_version"].(string); ok && value != "" {
		opts.ServerVersion = value
	}
	if opts.Transport != "stdio" && opts.Transport != "http" {
		return nil, fmt.Errorf("entry mcp: unsupported transport %q", opts.Transport)
	}
	return &Entry{opts: opts}, nil
}

func (e *Entry) Name() string { return "mcp" }

func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
	provider, ok := app.(Provider)
	if !ok {
		return errors.New("entry mcp: dispatcher does not provide MCP tools")
	}
	server := NewServer(app, provider, e.opts.ServerName, e.opts.ServerVersion)
	if e.opts.Transport == "stdio" {
		return e.runStdio(ctx, server)
	}
	return e.runHTTP(ctx, server)
}

func (e *Entry) runStdio(ctx context.Context, server *Server) error {
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	for {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
				return nil
			}
			return fmt.Errorf("entry mcp: decode: %w", err)
		}
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		if response := server.Handle(ctx, raw); response != nil {
			if err := encoder.Encode(response); err != nil {
				return fmt.Errorf("entry mcp: encode: %w", err)
			}
		}
	}
}

func (e *Entry) runHTTP(ctx context.Context, server *Server) error {
	httpServer := &http.Server{Addr: e.opts.Addr, Handler: e.httpHandler(server)}
	errCh := make(chan error, 1)
	go func() { errCh <- httpServer.ListenAndServe() }()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10e9)
		defer cancel()
		return httpServer.Shutdown(shutdown)
	}
}

func (e *Entry) httpHandler(server *Server) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Connection", "keep-alive")
			w.WriteHeader(http.StatusOK)
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			<-r.Context().Done()
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST, GET")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		response := server.Handle(r.Context(), raw)
		w.Header().Set("Content-Type", "application/json")
		if response == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	return mux
}
