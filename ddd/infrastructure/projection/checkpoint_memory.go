// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: In-memory projection checkpoints and leases
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
)

type memoryCheckpoint struct {
	position int64
	owner    string
	until    time.Time
}

// MemoryCheckpoints is a test/local checkpoint store. It is safe for
// concurrent use but does not survive process restarts.
type MemoryCheckpoints struct {
	mu    sync.Mutex
	items map[string]*memoryCheckpoint
}

var (
	_ CheckpointStore = (*MemoryCheckpoints)(nil)
	_ LeaseStore      = (*MemoryCheckpoints)(nil)
)

// NewMemoryCheckpoints creates an empty checkpoint store.
func NewMemoryCheckpoints() *MemoryCheckpoints {
	return &MemoryCheckpoints{items: make(map[string]*memoryCheckpoint)}
}

func (s *MemoryCheckpoints) entry(projection string) *memoryCheckpoint {
	entry, ok := s.items[projection]
	if !ok {
		entry = &memoryCheckpoint{}
		s.items[projection] = entry
	}
	return entry
}

// Load returns the current checkpoint position.
func (s *MemoryCheckpoints) Load(ctx context.Context, projection string) (int64, error) {
	if ctx != nil && ctx.Err() != nil {
		return 0, ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.items[projection]; ok {
		return entry.position, nil
	}
	return 0, nil
}

// Save advances a checkpoint. The memory store accepts a direct save without a
// lease when owner is empty.
func (s *MemoryCheckpoints) Save(ctx context.Context, _ core.Db, projection string, position int64, owner string) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if position < 0 {
		return ErrInvalidPosition
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entry(projection)
	if owner != "" {
		now := time.Now().UTC()
		if entry.owner != owner || (!entry.until.IsZero() && !entry.until.After(now)) {
			return ErrLeaseLost
		}
	}
	if position > entry.position {
		entry.position = position
	}
	return nil
}

// Reset sets a projection checkpoint back to zero for replay/rebuild.
func (s *MemoryCheckpoints) Reset(ctx context.Context, projection string) error {
	return s.Rewind(ctx, projection, 0)
}

// RewindTx is a transactional variant for rebuilds. Memory ignores tx.
func (s *MemoryCheckpoints) RewindTx(ctx context.Context, _ core.Db, projection string, position int64) error {
	return s.Rewind(ctx, projection, position)
}

// Rewind moves a projection checkpoint backward and clears its lease.
func (s *MemoryCheckpoints) Rewind(ctx context.Context, projection string, position int64) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if position < 0 {
		return ErrInvalidPosition
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entry(projection)
	entry.position = position
	entry.owner = ""
	entry.until = time.Time{}
	return nil
}

// Claim obtains or renews a lease when no other owner holds it.
func (s *MemoryCheckpoints) Claim(ctx context.Context, projection, owner string, ttl time.Duration) (bool, error) {
	if ctx != nil && ctx.Err() != nil {
		return false, ctx.Err()
	}
	if owner == "" || ttl <= 0 {
		return false, ErrInvalidLease
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entry(projection)
	now := time.Now().UTC()
	if entry.owner != "" && entry.owner != owner && entry.until.After(now) {
		return false, nil
	}
	entry.owner = owner
	entry.until = now.Add(ttl)
	return true, nil
}

// Release clears the lease when it belongs to owner.
func (s *MemoryCheckpoints) Release(ctx context.Context, projection, owner string) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.items[projection]
	if ok && entry.owner == owner {
		entry.owner = ""
		entry.until = time.Time{}
	}
	return nil
}
