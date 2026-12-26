// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector operational status
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"time"

	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

// Status is a snapshot of one projection's operational state.
type Status struct {
	Name           string    `json:"name"`
	Checkpoint     int64     `json:"checkpoint"`
	LatestPosition int64     `json:"latest_position"`
	Lag            int64     `json:"lag"`
	Failures       int64     `json:"failures"`
	Running        bool      `json:"running"`
	LastError      string    `json:"last_error,omitempty"`
	LastErrorAt    time.Time `json:"last_error_at,omitempty"`
}

// Status returns a snapshot built from the checkpoint, latest position,
// failure store and in-memory run state.
func (p *Projector) Status(ctx context.Context) (Status, error) {
	if p == nil {
		return Status{}, ErrProjectionNotRebuildable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	status := Status{Name: p.name}
	position, err := p.checkpoints.Load(ctx, p.name)
	if err != nil {
		return status, err
	}
	status.Checkpoint = position
	if latest, ok := p.store.(eventstore.PositionStore); ok {
		latestPosition, err := latest.LatestPosition(ctx)
		if err != nil {
			return status, err
		}
		status.LatestPosition = latestPosition
		if latestPosition > position {
			status.Lag = latestPosition - position
		}
	}
	if stats, ok := p.failures.(FailureStats); ok {
		count, err := stats.Count(ctx, p.name)
		if err != nil {
			return status, err
		}
		status.Failures = count
	}
	p.stateMu.RLock()
	status.Running = p.running
	if p.lastErr != nil {
		status.LastError = p.lastErr.Error()
		status.LastErrorAt = p.lastErrAt
	}
	p.stateMu.RUnlock()
	return status, nil
}

// Status returns status snapshots for every projector in the runner.
func (r *Runner) Status(ctx context.Context) ([]Status, error) {
	if r == nil {
		return nil, nil
	}
	out := make([]Status, 0, len(r.projectors))
	for _, projector := range r.projectors {
		status, err := projector.Status(ctx)
		if err != nil {
			return nil, err
		}
		out = append(out, status)
	}
	return out, nil
}
