// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection checkpoint contract
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"time"

	"github.com/darkerjoe/liongo/core"
)

var (
	// ErrInvalidPosition means a checkpoint position is negative.
	ErrInvalidPosition = errors.New("projection: invalid checkpoint position")
	// ErrInvalidLease means a lease owner or ttl is invalid.
	ErrInvalidLease = errors.New("projection: invalid lease")
)

// CheckpointStore persists the last successfully applied global event position
// for each projection.
type CheckpointStore interface {
	Load(ctx context.Context, projection string) (int64, error)
	// Save advances the checkpoint monotonically. When owner is non-empty the
	// store must verify that the lease still belongs to owner.
	Save(ctx context.Context, tx core.Db, projection string, position int64, owner string) error
	// Rewind moves the checkpoint backward to position and clears any lease.
	Rewind(ctx context.Context, projection string, position int64) error
	Reset(ctx context.Context, projection string) error
}

// LeaseStore is optionally implemented by checkpoint stores that support
// multiple projector instances.
type LeaseStore interface {
	Claim(ctx context.Context, projection, owner string, ttl time.Duration) (bool, error)
	Release(ctx context.Context, projection, owner string) error
}
