// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector options and validation
// +----------------------------------------------------------------------
package projection

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

// Options configures a Projector.
type Options struct {
	Store       eventstore.Store
	Projection  Projection
	Checkpoints CheckpointStore
	// Failures records events that exhaust all retry attempts. Optional.
	Failures FailureStore
	// Upcasters upgrades old event schema versions before projection. Optional.
	Upcasters []event.Upcaster
	// FailurePolicy controls stop/continue behavior after retries are exhausted.
	// The default is FailurePolicyStop.
	FailurePolicy FailurePolicy
	// Metrics receives projection counters and gauges. Optional.
	Metrics core.Metrics
	// DB is the transaction used for projection writes and checkpoint updates.
	// It may be nil for in-memory tests/projections.
	DB           core.Db
	BatchSize    int
	PollInterval time.Duration
	MaxAttempts  int
	Backoff      time.Duration
	// LeaseTTL enables multi-instance leases when positive.
	LeaseTTL time.Duration
	// Owner identifies this projector instance. It is generated when LeaseTTL
	// is enabled and Owner is empty.
	Owner string
}

// NewProjector validates config and creates a projector.
func NewProjector(opts Options) (*Projector, error) {
	if opts.Store == nil {
		return nil, errors.New("projection: event store is nil")
	}
	if opts.Projection == nil {
		return nil, errors.New("projection: projection is nil")
	}
	name := strings.TrimSpace(opts.Projection.Name())
	if name == "" {
		return nil, errors.New("projection: projection name is empty")
	}
	if opts.Checkpoints == nil {
		return nil, errors.New("projection: checkpoint store is nil")
	}
	if opts.BatchSize <= 0 {
		opts.BatchSize = 100
	}
	if opts.PollInterval <= 0 {
		opts.PollInterval = time.Second
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = 3
	}
	if opts.Backoff <= 0 {
		opts.Backoff = 100 * time.Millisecond
	}
	if opts.LeaseTTL > 0 {
		if _, ok := opts.Checkpoints.(LeaseStore); !ok {
			return nil, errors.New("projection: checkpoints do not support leases")
		}
		if opts.Owner == "" {
			hostname, _ := os.Hostname()
			opts.Owner = fmt.Sprintf("%s-%d-%d", hostname, os.Getpid(), time.Now().UnixNano())
		}
	} else {
		opts.Owner = ""
	}
	if opts.Metrics == nil {
		opts.Metrics = core.NoopMetrics{}
	}
	if opts.FailurePolicy != FailurePolicyStop && opts.FailurePolicy != FailurePolicyContinue {
		return nil, ErrInvalidFailurePolicy
	}
	if opts.FailurePolicy == FailurePolicyContinue && opts.Failures == nil {
		return nil, errors.New("projection: continue on failure requires a failure store")
	}
	return &Projector{
		store: opts.Store, projection: opts.Projection, checkpoints: opts.Checkpoints,
		failures: opts.Failures, upcasters: opts.Upcasters, failurePolicy: opts.FailurePolicy, metrics: opts.Metrics,
		db: opts.DB, batchSize: opts.BatchSize, pollInterval: opts.PollInterval,
		maxAttempts: opts.MaxAttempts, backoff: opts.Backoff,
		leaseTTL: opts.LeaseTTL, owner: opts.Owner, name: name,
	}, nil
}
