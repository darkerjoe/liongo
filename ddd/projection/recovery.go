// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Failure replay and checkpoint rewind helpers
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
)

// ReplayFailure rewinds a projection to just before its first recorded failure.
// It does not clear the failure record and does not clear or rebuild the read
// model; the projector will clear the record after a successful retry.
func ReplayFailure(ctx context.Context, checkpoints CheckpointStore, failures FailureStore, name string) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if checkpoints == nil {
		return 0, errors.New("projection: checkpoint store is nil")
	}
	if failures == nil {
		return 0, errors.New("projection: failure store is nil")
	}
	items, err := failures.List(ctx, name, 1)
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, ErrNoFailure
	}
	failure := items[0]
	if failure.Position <= 0 {
		return 0, ErrInvalidFailure
	}
	position := failure.Position - 1
	if err := checkpoints.Rewind(ctx, name, position); err != nil {
		return 0, err
	}
	return position, nil
}

// ReplayFailure rewinds this projector's checkpoint to just before its first
// recorded failure. The caller should keep the projector stopped while
// rewinding, then restart it.
func (p *Projector) ReplayFailure(ctx context.Context) (int64, error) {
	if p == nil {
		return 0, errors.New("projection: projector is nil")
	}
	return ReplayFailure(ctx, p.checkpoints, p.failures, p.name)
}
