// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector group lifecycle runner
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"fmt"
)

// Runner starts a group of projectors and performs graceful cancellation when
// one projector fails or the caller context is cancelled.
type Runner struct {
	projectors []*Projector
}

// NewRunner validates and creates a projector group.
func NewRunner(projectors ...*Projector) (*Runner, error) {
	if len(projectors) == 0 {
		return nil, errors.New("projection: runner has no projectors")
	}
	for i, projector := range projectors {
		if projector == nil {
			return nil, fmt.Errorf("projection: projector %d is nil", i)
		}
	}
	return &Runner{projectors: append([]*Projector(nil), projectors...)}, nil
}

// Run starts all projectors and waits until all stop. A projector error cancels
// the others. Caller cancellation is treated as a graceful stop.
func (r *Runner) Run(ctx context.Context) error {
	if r == nil || len(r.projectors) == 0 {
		return errors.New("projection: runner is empty")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	errCh := make(chan error, len(r.projectors))
	for _, projector := range r.projectors {
		go func(p *Projector) {
			errCh <- p.Run(runCtx)
		}(projector)
	}
	var firstErr error
	for range r.projectors {
		err := <-errCh
		if err == nil || isContextStop(err) {
			continue
		}
		if firstErr == nil {
			firstErr = err
			cancel()
		}
	}
	return firstErr
}

func isContextStop(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
