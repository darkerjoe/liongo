// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Query contracts and dispatcher
// +----------------------------------------------------------------------
package query

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var (
	// ErrInvalidQuery means the query or its name is invalid.
	ErrInvalidQuery = errors.New("query: invalid query")
	// ErrUnknownQuery means no handler is registered for the query.
	ErrUnknownQuery = errors.New("query: unknown query")
	// ErrDuplicateHandler means a query name is registered twice.
	ErrDuplicateHandler = errors.New("query: duplicate handler")
)

// Query is the read-side contract. Query handlers read read models through a
// DAO or equivalent; they must not load aggregates to produce side effects.
type Query interface {
	QueryName() string
}

// Handler handles one query and returns a result DTO.
type Handler interface {
	Handle(ctx context.Context, query Query) (any, error)
}

// Middleware wraps a query handler.
type Middleware func(next Handler) Handler

// Dispatcher routes queries to registered handlers.
type Dispatcher struct {
	mu         sync.RWMutex
	handlers   map[string]Handler
	middleware []Middleware
}

// NewDispatcher creates a query dispatcher with optional middleware.
func NewDispatcher(middleware ...Middleware) *Dispatcher {
	return &Dispatcher{handlers: make(map[string]Handler), middleware: append([]Middleware(nil), middleware...)}
}

// Register binds a handler to a query name.
func (d *Dispatcher) Register(name string, handler Handler) error {
	if d == nil {
		return errors.New("query: dispatcher is nil")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: empty name", ErrInvalidQuery)
	}
	if handler == nil {
		return fmt.Errorf("%w: nil handler for %s", ErrInvalidQuery, name)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, exists := d.handlers[name]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateHandler, name)
	}
	d.handlers[name] = handler
	return nil
}

// Dispatch executes the handler for query with the configured middleware.
func (d *Dispatcher) Dispatch(ctx context.Context, query Query) (any, error) {
	if d == nil || query == nil {
		return nil, ErrInvalidQuery
	}
	name := strings.TrimSpace(query.QueryName())
	if name == "" {
		return nil, fmt.Errorf("%w: empty name", ErrInvalidQuery)
	}
	d.mu.RLock()
	handler, ok := d.handlers[name]
	d.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownQuery, name)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	for i := len(d.middleware) - 1; i >= 0; i-- {
		if d.middleware[i] != nil {
			handler = d.middleware[i](handler)
		}
	}
	return handler.Handle(ctx, query)
}

// HandlerFunc adapts a function to a Handler.
type HandlerFunc func(ctx context.Context, query Query) (any, error)

func (f HandlerFunc) Handle(ctx context.Context, query Query) (any, error) {
	return f(ctx, query)
}

// QueryHandler adapts a typed function to a Handler.
func QueryHandler[Q Query, R any](fn func(ctx context.Context, query Q) (R, error)) Handler {
	return HandlerFunc(func(ctx context.Context, raw Query) (any, error) {
		query, ok := raw.(Q)
		if !ok {
			return nil, fmt.Errorf("%w: unexpected %T", ErrInvalidQuery, raw)
		}
		return fn(ctx, query)
	})
}

// RegisterTyped registers a typed query handler without manual type assertions.
func RegisterTyped[Q Query, R any](dispatcher *Dispatcher, name string, fn func(ctx context.Context, query Q) (R, error)) error {
	return dispatcher.Register(name, QueryHandler(fn))
}

// DispatchTyped dispatches a typed query and converts its result.
func DispatchTyped[Q Query, R any](ctx context.Context, dispatcher *Dispatcher, query Q) (R, error) {
	var zero R
	raw, err := dispatcher.Dispatch(ctx, query)
	if err != nil {
		return zero, err
	}
	if raw == nil {
		return zero, nil
	}
	result, ok := raw.(R)
	if !ok {
		return zero, fmt.Errorf("%w: result has unexpected type %T", ErrInvalidQuery, raw)
	}
	return result, nil
}
