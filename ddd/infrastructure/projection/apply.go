// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector retry, failure recording, and transaction application
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

func (p *Projector) applyWithRetry(ctx context.Context, record event.Record) error {
	tags := map[string]string{"projection": p.name}
	started := time.Now()
	var lastErr error
	for attempt := 1; attempt <= p.maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		lastErr = p.applyOnce(ctx, record)
		if lastErr == nil {
			if p.failures != nil {
				_ = p.failures.Clear(ctx, p.name, record.Position)
			}
			p.metrics.Counter("liongo_projection_events_total", 1, tags)
			p.metrics.Gauge("liongo_projection_checkpoint_position", float64(record.Position), tags)
			p.metrics.Histogram("liongo_projection_apply_duration_seconds", time.Since(started).Seconds(), tags)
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

	wrapped := fmt.Errorf("%w: %v", ErrProjectionFailed, lastErr)
	if p.failures != nil {
		failure := Failure{
			Projection: p.name,
			Position:   record.Position,
			EventID:    record.ID,
			Attempts:   p.maxAttempts,
			Error:      lastErr.Error(),
			FailedAt:   time.Now().UTC(),
		}
		if err := p.failures.Record(ctx, p.db, failure); err != nil {
			return errors.Join(wrapped, fmt.Errorf("projection: record failure: %w", err))
		}
	}
	p.metrics.Counter("liongo_projection_failures_total", 1, tags)
	p.metrics.Histogram("liongo_projection_apply_duration_seconds", time.Since(started).Seconds(), tags)
	if p.failurePolicy == FailurePolicyContinue {
		if err := p.checkpoints.Save(ctx, p.db, p.name, record.Position, p.owner); err != nil {
			return errors.Join(wrapped, fmt.Errorf("projection: advance past failed event: %w", err))
		}
		p.metrics.Counter("liongo_projection_events_skipped_total", 1, tags)
		return nil
	}
	return wrapped
}

func (p *Projector) applyOnce(ctx context.Context, record event.Record) error {
	envelope, err := event.Upcast(record.Envelope, p.upcasters)
	if err != nil {
		return err
	}
	record.Envelope = envelope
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
