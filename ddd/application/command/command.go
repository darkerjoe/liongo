// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command contracts and dispatcher
// +----------------------------------------------------------------------
package command

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var (
	// ErrInvalidCommand means the command or its name is invalid.
	ErrInvalidCommand = errors.New("command: invalid command")
	// ErrUnknownCommand means no handler is registered for the command.
	ErrUnknownCommand = errors.New("command: unknown command")
	// ErrDuplicateHandler means a command name is registered twice.
	ErrDuplicateHandler = errors.New("command: duplicate handler")
)

// Command is the write-side application contract. Command handlers must not
// mutate read models directly; they change aggregates and persist through a
// Repository.
type Command interface {
	CommandName() string
}

// Handler handles one command. Middleware can wrap handlers for validation,
// authorization, idempotency, transactions and tracing.
type Handler interface {
	Handle(ctx context.Context, command Command) error
}

// Middleware wraps a command handler.
type Middleware func(next Handler) Handler

// Dispatcher routes commands to registered handlers.
type Dispatcher struct {
	mu         sync.RWMutex
	handlers   map[string]Handler
	middleware []Middleware
}

// NewDispatcher creates a command dispatcher with optional middleware. The
// first middleware is the outermost layer.
func NewDispatcher(middleware ...Middleware) *Dispatcher {
	return &Dispatcher{handlers: make(map[string]Handler), middleware: append([]Middleware(nil), middleware...)}
}

// Register binds a handler to a command name.
func (d *Dispatcher) Register(name string, handler Handler) error {
	if d == nil {
		return errors.New("command: dispatcher is nil")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: empty name", ErrInvalidCommand)
	}
	if handler == nil {
		return fmt.Errorf("%w: nil handler for %s", ErrInvalidCommand, name)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, exists := d.handlers[name]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateHandler, name)
	}
	d.handlers[name] = handler
	return nil
}

// Dispatch executes the handler for command with the configured middleware.
func (d *Dispatcher) Dispatch(ctx context.Context, command Command) error {
	if d == nil || command == nil {
		return ErrInvalidCommand
	}
	name := strings.TrimSpace(command.CommandName())
	if name == "" {
		return fmt.Errorf("%w: empty name", ErrInvalidCommand)
	}
	d.mu.RLock()
	handler, ok := d.handlers[name]
	d.mu.RUnlock()
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownCommand, name)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	for i := len(d.middleware) - 1; i >= 0; i-- {
		if d.middleware[i] != nil {
			handler = d.middleware[i](handler)
		}
	}
	return handler.Handle(ctx, command)
}

// HandlerFunc adapts a function to a Handler.
type HandlerFunc func(ctx context.Context, command Command) error

func (f HandlerFunc) Handle(ctx context.Context, command Command) error {
	return f(ctx, command)
}

// CommandHandler adapts a typed function to a Handler.
func CommandHandler[C Command](fn func(ctx context.Context, command C) error) Handler {
	return HandlerFunc(func(ctx context.Context, raw Command) error {
		command, ok := raw.(C)
		if !ok {
			return fmt.Errorf("%w: unexpected %T", ErrInvalidCommand, raw)
		}
		return fn(ctx, command)
	})
}

// RegisterTyped registers a typed command handler without manual type assertions.
func RegisterTyped[C Command](dispatcher *Dispatcher, name string, fn func(ctx context.Context, command C) error) error {
	return dispatcher.Register(name, CommandHandler(fn))
}

// DispatchTyped dispatches a typed command.
func DispatchTyped[C Command](ctx context.Context, dispatcher *Dispatcher, command C) error {
	return dispatcher.Dispatch(ctx, command)
}
