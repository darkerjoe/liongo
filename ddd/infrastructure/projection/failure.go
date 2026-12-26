// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection failure record contract
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"time"

	"github.com/darkerjoe/liongo/core"
)

var (
	// ErrInvalidFailure means a failure record is missing required fields.
	ErrInvalidFailure = errors.New("projection: invalid failure record")
)

// Failure is a record of an event that exhausted projection retries.
type Failure struct {
	Projection string
	Position   int64
	EventID    string
	Attempts   int
	Error      string
	FailedAt   time.Time
}

// FailureStore persists projection failures for inspection and manual recovery.
type FailureStore interface {
	Record(ctx context.Context, tx core.Db, failure Failure) error
	List(ctx context.Context, projection string, limit int) ([]Failure, error)
	Clear(ctx context.Context, projection string, position int64) error
}

// FailureStats exposes failure counts for status/health endpoints.
type FailureStats interface {
	Count(ctx context.Context, projection string) (int64, error)
}

// FailureClearer clears all failure records for a projection during rebuild.
type FailureClearer interface {
	ClearAll(ctx context.Context, projection string) error
}
