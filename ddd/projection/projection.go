// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection contract and errors
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
)

var (
	// ErrLeaseLost means the checkpoint lease no longer belongs to the projector.
	ErrLeaseLost = errors.New("projection: lease lost")
	// ErrProjectionFailed means the projection handler returned an error after retries.
	ErrProjectionFailed = errors.New("projection: apply failed")
	// ErrNoFailure means the projection has no recorded failure to replay.
	ErrNoFailure = errors.New("projection: no failure record")
)

// Projection applies one durable event to a read model. Apply must be
// idempotent and must use tx for all database writes.
type Projection interface {
	Name() string
	Apply(ctx context.Context, tx core.Db, record event.Record) error
}
