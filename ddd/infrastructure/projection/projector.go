// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector runtime with checkpointing
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

// Projector consumes a durable event stream and applies one Projection.
type Projector struct {
	store         eventstore.Store
	projection    Projection
	checkpoints   CheckpointStore
	failures      FailureStore
	upcasters     []event.Upcaster
	failurePolicy FailurePolicy
	metrics       core.Metrics
	db            core.Db
	batchSize     int
	pollInterval  time.Duration
	maxAttempts   int
	backoff       time.Duration
	leaseTTL      time.Duration
	owner         string
	name          string
	stateMu       sync.RWMutex
	running       bool
	lastErr       error
	lastErrAt     time.Time
}

// RunOnce processes at most one batch. A zero count without error means no
// events (or no lease) are currently available.
func (p *Projector) RunOnce(ctx context.Context) (processed int, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var lease LeaseStore
	if p.leaseTTL > 0 {
		lease = p.checkpoints.(LeaseStore)
		claimed, claimErr := lease.Claim(ctx, p.name, p.owner, p.leaseTTL)
		if claimErr != nil {
			return 0, claimErr
		}
		if !claimed {
			return 0, nil
		}
		defer func() {
			if releaseErr := lease.Release(context.Background(), p.name, p.owner); releaseErr != nil && err == nil {
				err = releaseErr
			}
		}()
	}

	position, err := p.checkpoints.Load(ctx, p.name)
	if err != nil {
		return 0, err
	}
	records, err := p.store.Read(ctx, position, p.batchSize)
	if err != nil {
		return 0, err
	}
	for i := range records {
		if err := p.applyWithRetry(ctx, records[i]); err != nil {
			return i, err
		}
		processed++
	}
	return processed, nil
}

// Run continuously polls the stream until ctx is cancelled or a projection
// error exhausts its retries.
func (p *Projector) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	p.setState(true, nil)
	defer p.setState(false, nil)
	for {
		processed, err := p.RunOnce(ctx)
		if err != nil {
			p.setLastError(err)
			_ = p.ReportMetrics(ctx)
			return err
		}
		if _, noop := p.metrics.(core.NoopMetrics); !noop {
			_ = p.ReportMetrics(ctx)
		}
		if processed > 0 {
			continue
		}
		timer := time.NewTimer(p.pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (p *Projector) setState(running bool, err error) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.running = running
	if err != nil {
		p.lastErr = err
		p.lastErrAt = time.Now().UTC()
	} else if running {
		p.lastErr = nil
		p.lastErrAt = time.Time{}
	}
}

func (p *Projector) setLastError(err error) {
	p.stateMu.Lock()
	defer p.stateMu.Unlock()
	p.lastErr = err
	if err != nil {
		p.lastErrAt = time.Now().UTC()
	}
}

// Reset sets the checkpoint back to zero. The caller must also clear or rebuild
// the projection's read model before replaying.
func (p *Projector) Reset(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	return p.checkpoints.Reset(ctx, p.name)
}
