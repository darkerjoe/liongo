// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package retention provides a periodic authz audit retention task.
// +----------------------------------------------------------------------

// Package retention provides a periodic authz audit retention task.
package retention

import (
	"context"
	"errors"
	"time"

	"github.com/darkerjoe/liongo/core"
)

// RunResult describes one retention pass for status and metrics adapters.
type RunResult struct {
	StartedAt  time.Time
	FinishedAt time.Time
	Pruned     int64
	Err        error
}

// Policy controls periodic audit pruning.
type Policy struct {
	Pruner    core.AuditPruner
	Interval  time.Duration
	RetainFor time.Duration
	Limit     int
	Now       func() time.Time
	// Observer is optional; it receives each Prune result. Admin adapters use
	// it to expose last-run status without coupling the core task to HTTP.
	Observer func(ctx context.Context, result RunResult)
}

// Run executes pruning until ctx is canceled.
func (p Policy) Run(ctx context.Context) error {
	if p.Pruner == nil {
		return errors.New("authz retention: pruner is required")
	}
	if p.Interval <= 0 {
		return errors.New("authz retention: interval must be positive")
	}
	if p.RetainFor < 0 {
		return errors.New("authz retention: retain duration cannot be negative")
	}
	if _, err := p.Prune(ctx); err != nil {
		return err
	}
	ticker := time.NewTicker(p.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if _, err := p.Prune(ctx); err != nil {
				return err
			}
		}
	}
}

// Prune executes one retention pass.
func (p Policy) Prune(ctx context.Context) (int64, error) {
	started := time.Now()
	finish := func(count int64, err error) (int64, error) {
		if p.Observer != nil {
			p.Observer(ctx, RunResult{StartedAt: started, FinishedAt: time.Now(), Pruned: count, Err: err})
		}
		return count, err
	}
	if p.Pruner == nil {
		return finish(0, errors.New("authz retention: pruner is required"))
	}
	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	before := now().Add(-p.RetainFor)
	count, err := p.Pruner.PruneAudit(ctx, before, p.Limit)
	return finish(count, err)
}
