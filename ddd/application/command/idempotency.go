// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command idempotency middleware and memory store
// +----------------------------------------------------------------------
package command

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	// ErrDuplicateCommand means the command id was already claimed.
	ErrDuplicateCommand = errors.New("command: duplicate command")
	// ErrIdempotencyKeyMissing means a command has no stable id.
	ErrIdempotencyKeyMissing = errors.New("command: idempotency key missing")
)

// Identified is implemented by commands that carry a caller-supplied stable id.
type Identified interface {
	CommandID() string
}

// IdempotencyStore records in-flight/completed commands by key.
type IdempotencyStore interface {
	Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Complete(ctx context.Context, key string) error
	Release(ctx context.Context, key string) error
}

// MemoryIdempotency is an in-memory idempotency store for tests/local use.
type MemoryIdempotency struct {
	mu      sync.Mutex
	expires map[string]time.Time
}

// NewMemoryIdempotency creates an empty memory idempotency store.
func NewMemoryIdempotency() *MemoryIdempotency {
	return &MemoryIdempotency{expires: make(map[string]time.Time)}
}

func (s *MemoryIdempotency) Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if ctx != nil && ctx.Err() != nil {
		return false, ctx.Err()
	}
	if key == "" || ttl <= 0 {
		return false, ErrIdempotencyKeyMissing
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if expiry, ok := s.expires[key]; ok && now.Before(expiry) {
		return false, nil
	}
	s.expires[key] = now.Add(ttl)
	return true, nil
}

func (s *MemoryIdempotency) Complete(ctx context.Context, key string) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

func (s *MemoryIdempotency) Release(ctx context.Context, key string) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.expires, key)
	return nil
}

// IdempotencyMiddleware prevents a command id from executing twice while its
// key is held. Commands without a stable id are rejected when the middleware is
// installed.
func IdempotencyMiddleware(store IdempotencyStore, ttl time.Duration) Middleware {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, cmd Command) error {
			if store == nil {
				return errors.New("command: idempotency store is nil")
			}
			identified, ok := cmd.(Identified)
			if !ok {
				return ErrIdempotencyKeyMissing
			}
			id := identified.CommandID()
			if id == "" {
				return ErrIdempotencyKeyMissing
			}
			key := cmd.CommandName() + ":" + id
			acquired, err := store.Acquire(ctx, key, ttl)
			if err != nil {
				return err
			}
			if !acquired {
				return fmt.Errorf("%w: %s", ErrDuplicateCommand, key)
			}
			if err := next.Handle(ctx, cmd); err != nil {
				_ = store.Release(ctx, key)
				return err
			}
			if err := store.Complete(ctx, key); err != nil {
				return fmt.Errorf("command: complete idempotency: %w", err)
			}
			return nil
		})
	}
}
