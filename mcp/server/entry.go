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
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/google/uuid"
)

func init() {
	core.RegisterEntry("mcp", New)
}

// Options configures the MCP entry.
type Options struct {
	Transport      string
	Addr           string
	ServerName     string
	ServerVersion  string
	AllowedOrigins []string
	Auth           func(*http.Request) error
	ToolTimeout    time.Duration
	SessionTTL     time.Duration
	MaxSessions    int
	OAuth          *OAuthConfig
}

// Entry is the built-in MCP server entry.
type Entry struct {
	opts      Options
	mu        sync.Mutex
	sessions  map[string]sessionEntry
	nextOrder uint64
}

type sessionEntry struct {
	expires time.Time
	order   uint64
}

func New(config map[string]any) (core.Entry, error) {
	opts := Options{Transport: "stdio", Addr: ":8090", ServerName: "liongo", ServerVersion: "1.0.0", ToolTimeout: 30 * time.Second, SessionTTL: 30 * time.Minute, MaxSessions: 10000}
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
	if origins, ok := config["allowed_origins"].([]string); ok {
		opts.AllowedOrigins = origins
	}
	if auth, ok := config["auth"].(func(*http.Request) error); ok {
		opts.Auth = auth
	}
	if timeout, ok := config["tool_timeout"].(time.Duration); ok && timeout > 0 {
		opts.ToolTimeout = timeout
	}
	if ttl, ok := config["session_ttl"].(time.Duration); ok && ttl > 0 {
		opts.SessionTTL = ttl
	}
	if max, ok := config["max_sessions"].(int); ok && max > 0 {
		opts.MaxSessions = max
	}
	if oauth, ok := config["oauth"].(*OAuthConfig); ok {
		if oauth.OAuth == nil {
			return nil, fmt.Errorf("entry mcp: oauth driver is required")
		}
		opts.OAuth = oauth
	}
	if raw, ok := config["oauth"].(map[string]any); ok {
		driver, _ := raw["driver"].(string)
		if driver == "" {
			return nil, fmt.Errorf("entry mcp: oauth driver is required")
		}
		driverConfig, _ := raw["config"].(map[string]any)
		verifier, err := core.NewOAuth(driver, driverConfig)
		if err != nil {
			return nil, fmt.Errorf("entry mcp: create oauth driver: %w", err)
		}
		oauth := &OAuthConfig{OAuth: verifier}
		oauth.Audience, _ = raw["audience"].(string)
		oauth.ResourceMetadataURL, _ = raw["resource_metadata_url"].(string)
		oauth.AuthorizationServers = stringList(raw["authorization_servers"])
		oauth.Scopes = stringList(raw["scopes"])
		opts.OAuth = oauth
	}
	return &Entry{opts: opts, sessions: make(map[string]sessionEntry)}, nil
}

func (e *Entry) Name() string { return "mcp" }

func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
	provider, ok := app.(Provider)
	if !ok {
		return errors.New("entry mcp: dispatcher does not provide MCP tools")
	}
	server := NewServer(app, provider, e.opts.ServerName, e.opts.ServerVersion)
	server.SetToolTimeout(e.opts.ToolTimeout)
	if binder, ok := app.(interface{ SetMCPNotifier(func(string, any)) }); ok {
		binder.SetMCPNotifier(server.Publish)
	}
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
	if e.opts.OAuth != nil {
		mux.HandleFunc("/.well-known/oauth-protected-resource", e.oauthMetadata)
	}
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if e.opts.OAuth != nil {
			principal, err := e.authenticateOAuth(r)
			if err != nil {
				e.oauthChallenge(w, r, err)
				return
			}
			r = r.WithContext(core.WithPrincipal(r.Context(), principal))
		} else if e.opts.Auth != nil {
			if err := e.opts.Auth(r); err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		if !e.originAllowed(r) {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		sessionID := r.Header.Get("Mcp-Session-Id")
		switch r.Method {
		case http.MethodGet:
			e.serveSSE(server, w, r)
			return
		case http.MethodDelete:
			e.removeSession(sessionID)
			w.WriteHeader(http.StatusNoContent)
			return
		case http.MethodPost:
		default:
			w.Header().Set("Allow", "POST, GET, DELETE")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		var envelope struct {
			Method string `json:"method"`
		}
		_ = json.Unmarshal(raw, &envelope)
		if envelope.Method != "initialize" && !e.sessionValid(sessionID) {
			http.Error(w, "invalid session", http.StatusNotFound)
			return
		}
		response := server.Handle(r.Context(), raw)
		w.Header().Set("Content-Type", "application/json")
		if response == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		if envelope.Method == "initialize" {
			w.Header().Set("Mcp-Session-Id", e.createSession())
		}
		_ = json.NewEncoder(w).Encode(response)
	})
	return mux
}

func (e *Entry) originAllowed(r *http.Request) bool {
	if len(e.opts.AllowedOrigins) == 0 {
		return true
	}
	origin := r.Header.Get("Origin")
	for _, allowed := range e.opts.AllowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}

func (e *Entry) serveSSE(server *Server, w http.ResponseWriter, r *http.Request) {
	// Subscribe before flushing headers so a publish that happens immediately
	// after the client observes the response cannot be lost.
	notifications, unsubscribe := server.Subscribe()
	defer unsubscribe()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		flusher.Flush()
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case message := <-notifications:
			if _, err := fmt.Fprintf(w, "data: %s\n\n", message); err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		case <-ticker.C:
			if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}

func (e *Entry) createSession() string {
	now := time.Now()
	id := uuid.NewString()
	e.mu.Lock()
	for key, entry := range e.sessions {
		if now.After(entry.expires) {
			delete(e.sessions, key)
		}
	}
	if e.opts.MaxSessions > 0 && len(e.sessions) >= e.opts.MaxSessions {
		var oldest string
		var oldestOrder uint64
		for key, entry := range e.sessions {
			if oldest == "" || entry.order < oldestOrder {
				oldest = key
				oldestOrder = entry.order
			}
		}
		delete(e.sessions, oldest)
	}
	e.nextOrder++
	e.sessions[id] = sessionEntry{expires: now.Add(e.opts.SessionTTL), order: e.nextOrder}
	e.mu.Unlock()
	return id
}

func (e *Entry) sessionValid(id string) bool {
	if id == "" {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	entry, ok := e.sessions[id]
	if !ok {
		return false
	}
	if time.Now().After(entry.expires) {
		delete(e.sessions, id)
		return false
	}
	return true
}

func (e *Entry) removeSession(id string) {
	if id == "" {
		return
	}
	e.mu.Lock()
	delete(e.sessions, id)
	e.mu.Unlock()
}

func stringList(value any) []string {
	switch items := value.(type) {
	case []string:
		return append([]string(nil), items...)
	case []any:
		out := make([]string, 0, len(items))
		for _, item := range items {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	case string:
		return strings.Fields(items)
	default:
		return nil
	}
}
