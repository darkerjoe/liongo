// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Optional standalone admin HTTP server
// +----------------------------------------------------------------------
package admin

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// Server is an optional standalone admin HTTP listener. It is useful when the
// project wants the management API on a separate internal port. Mounting
// Registry.Handler on an existing mux remains supported.
type Server struct {
	Addr            string
	Handler         http.Handler
	ShutdownTimeout time.Duration
}

// NewServer creates an optional standalone admin server.
func NewServer(addr string, handler http.Handler) *Server {
	return &Server{
		Addr: addr, Handler: handler,
		ShutdownTimeout: 5 * time.Second,
	}
}

// Run listens until ctx is cancelled or the listener fails.
func (s *Server) Run(ctx context.Context) error {
	if s == nil || s.Handler == nil {
		return errors.New("admin: server handler is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	server := &http.Server{Addr: s.Addr, Handler: s.Handler}
	errCh := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()
	select {
	case <-ctx.Done():
		timeout := s.ShutdownTimeout
		if timeout <= 0 {
			timeout = 5 * time.Second
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
