// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package grpc provides the built-in gRPC entry shell.
// +----------------------------------------------------------------------

// Package grpc provides the built-in gRPC entry shell.
package grpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"google.golang.org/grpc"
)

func init() {
	core.RegisterEntry("grpc", New)
}

// RegisterFunc registers gRPC services; it receives the unified dispatcher.
type RegisterFunc func(server *grpc.Server, app core.Dispatcher)

// Options configures the gRPC entry.
type Options struct {
	Addr     string
	Register RegisterFunc
}

// Entry is the built-in gRPC entry shell.
type Entry struct {
	opts Options
}

// New creates the gRPC entry.
func New(config map[string]any) (core.Entry, error) {
	opts := Options{}
	opts.Addr, _ = config["addr"].(string)
	opts.Register, _ = config["register"].(RegisterFunc)
	if opts.Addr == "" {
		return nil, errors.New("entry grpc: addr is required")
	}
	if opts.Register == nil {
		return nil, errors.New("entry grpc: register is required")
	}
	return &Entry{opts: opts}, nil
}

func (e *Entry) Name() string { return "grpc" }

func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
	listener, err := net.Listen("tcp", e.opts.Addr)
	if err != nil {
		return fmt.Errorf("entry grpc: listen %s: %w", e.opts.Addr, err)
	}
	server := grpc.NewServer()
	e.opts.Register(server, app)
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve(listener) }()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		stopped := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(10 * time.Second):
			server.Stop()
		}
		return nil
	}
}
