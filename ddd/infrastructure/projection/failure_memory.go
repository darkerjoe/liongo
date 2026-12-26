// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: In-memory projection failure store
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
)

type failureKey struct {
	projection string
	position   int64
}

// MemoryFailures is a concurrency-safe in-memory failure store for tests/local dev.
type MemoryFailures struct {
	mu    sync.Mutex
	items map[failureKey]Failure
}

var _ FailureStore = (*MemoryFailures)(nil)

// NewMemoryFailures creates an empty failure store.
func NewMemoryFailures() *MemoryFailures {
	return &MemoryFailures{items: make(map[failureKey]Failure)}
}

func validateFailure(failure Failure) error {
	if failure.Projection == "" || failure.Position < 0 || failure.EventID == "" || failure.Attempts <= 0 {
		return ErrInvalidFailure
	}
	return nil
}

// Record stores or replaces a failure for the same projection/position.
func (s *MemoryFailures) Record(ctx context.Context, _ core.Db, failure Failure) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if failure.FailedAt.IsZero() {
		failure.FailedAt = time.Now().UTC()
	}
	if err := validateFailure(failure); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[failureKey{projection: failure.Projection, position: failure.Position}] = failure
	return nil
}

// List returns failures for one projection ordered by position.
func (s *MemoryFailures) List(ctx context.Context, projection string, limit int) ([]Failure, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if limit <= 0 {
		limit = 100
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Failure, 0)
	for key, failure := range s.items {
		if key.projection == projection {
			out = append(out, failure)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Position < out[j].Position })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// Clear removes one failure record.
func (s *MemoryFailures) Clear(ctx context.Context, projection string, position int64) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, failureKey{projection: projection, position: position})
	return nil
}

// Count returns the number of failure records for a projection.
func (s *MemoryFailures) Count(ctx context.Context, projection string) (int64, error) {
	if ctx != nil && ctx.Err() != nil {
		return 0, ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int64
	for key := range s.items {
		if key.projection == projection {
			count++
		}
	}
	return count, nil
}

// ClearAll removes every failure record for a projection.
func (s *MemoryFailures) ClearAll(ctx context.Context, projection string) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for key := range s.items {
		if key.projection == projection {
			delete(s.items, key)
		}
	}
	return nil
}
