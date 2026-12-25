// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector retry and transaction application
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
)

func (p *Projector) applyWithRetry(ctx context.Context, record event.Record) error {
	var lastErr error
	for attempt := 1; attempt <= p.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		lastErr = p.applyOnce(ctx, record)
		if lastErr == nil {
			return nil
		}
		if errors.Is(lastErr, ErrLeaseLost) {
			return lastErr
		}
		if attempt == p.maxAttempts {
			break
		}
		timer := time.NewTimer(p.backoff * time.Duration(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return fmt.Errorf("%w: %v", ErrProjectionFailed, lastErr)
}

func (p *Projector) applyOnce(ctx context.Context, record event.Record) error {
	if p.db != nil {
		return p.db.Transaction(func(tx core.Db) error {
			if err := p.projection.Apply(ctx, tx, record); err != nil {
				return err
			}
			return p.checkpoints.Save(ctx, tx, p.name, record.Position, p.owner)
		})
	}
	if err := p.projection.Apply(ctx, nil, record); err != nil {
		return err
	}
	return p.checkpoints.Save(ctx, nil, p.name, record.Position, p.owner)
}
