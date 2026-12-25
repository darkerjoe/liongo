// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection read-model rebuild contract and operation
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/core"
)

// Rebuilder is an optional Projection capability. Clear must remove only this
// projection's read model and must be idempotent. The checkpoint is reset in the
// same transaction when DB is configured.
type Rebuilder interface {
	Clear(ctx context.Context, tx core.Db) error
}

// TransactionalRewinder is implemented by checkpoint stores that can rewind
// inside a caller transaction. It keeps read-model clearing and checkpoint
// reset atomic.
type TransactionalRewinder interface {
	RewindTx(ctx context.Context, tx core.Db, projection string, position int64) error
}

// Rebuild clears the read model and rewinds the checkpoint to zero. The
// projector is not started automatically; restart or run it after Rebuild
// returns. If leases are enabled, the lease is acquired for the operation.
func (p *Projector) Rebuild(ctx context.Context) error {
	if p == nil {
		return errors.New("projection: projector is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	rebuilder, ok := p.projection.(Rebuilder)
	if !ok {
		return ErrProjectionNotRebuildable
	}
	var lease LeaseStore
	if p.leaseTTL > 0 {
		lease = p.checkpoints.(LeaseStore)
		claimed, err := lease.Claim(ctx, p.name, p.owner, p.leaseTTL)
		if err != nil {
			return err
		}
		if !claimed {
			return ErrLeaseNotAcquired
		}
		defer func() { _ = lease.Release(context.Background(), p.name, p.owner) }()
	}
	reset := func(tx core.Db) error {
		if err := rebuilder.Clear(ctx, tx); err != nil {
			return fmt.Errorf("projection: clear read model: %w", err)
		}
		if tx == nil {
			return p.checkpoints.Rewind(ctx, p.name, 0)
		}
		rewinder, ok := p.checkpoints.(TransactionalRewinder)
		if !ok {
			return errors.New("projection: checkpoint store does not support transactional rewind")
		}
		return rewinder.RewindTx(ctx, tx, p.name, 0)
	}
	if p.db != nil {
		if err := p.db.Transaction(func(tx core.Db) error { return reset(tx) }); err != nil {
			return err
		}
	} else if err := reset(nil); err != nil {
		return err
	}
	if clearer, ok := p.failures.(FailureClearer); ok {
		if err := clearer.ClearAll(ctx, p.name); err != nil {
			return fmt.Errorf("projection: clear failures: %w", err)
		}
	}
	p.setLastError(nil)
	return nil
}
