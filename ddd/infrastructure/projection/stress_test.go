// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection stress and fault-injection tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

func TestProjectorStressReplay(t *testing.T) {
	ctx := context.Background()
	envelopes := make([]event.Envelope, 500)
	for i := range envelopes {
		envelopes[i] = projectionEnvelope(fmt.Sprintf("e%d", i))
	}
	store := newProjectionStore(t, envelopes...)
	checkpoints := NewMemoryCheckpoints()
	projector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
		BatchSize: 50, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	processed := 0
	for {
		count, err := projector.RunOnce(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			break
		}
		processed += count
	}
	if processed != len(envelopes) {
		t.Fatalf("processed=%d, want %d", processed, len(envelopes))
	}
	if err := projector.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	replayed := 0
	for {
		count, err := projector.RunOnce(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			break
		}
		replayed += count
	}
	if replayed != len(envelopes) {
		t.Fatalf("replayed=%d, want %d", replayed, len(envelopes))
	}
}

func TestProjectorRestartFromCheckpoint(t *testing.T) {
	ctx := context.Background()
	envelopes := make([]event.Envelope, 50)
	for i := range envelopes {
		envelopes[i] = projectionEnvelope(fmt.Sprintf("restart-%d", i))
	}
	store := newProjectionStore(t, envelopes...)
	checkpoints := NewMemoryCheckpoints()
	first, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if processed, err := first.RunOnce(ctx); err != nil || processed != 10 {
		t.Fatalf("first processed=%d err=%v", processed, err)
	}
	second, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	processed := 0
	for {
		count, err := second.RunOnce(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			break
		}
		processed += count
	}
	if processed != 40 {
		t.Fatalf("restart processed=%d, want 40", processed)
	}
	if position, _ := checkpoints.Load(ctx, second.name); position != 50 {
		t.Fatalf("checkpoint=%d, want 50", position)
	}
}

type faultReadStore struct {
	*eventstore.Memory
	failures atomic.Int32
}

func (s *faultReadStore) Read(ctx context.Context, fromPosition int64, limit int) ([]event.Record, error) {
	if s.failures.Add(-1) >= 0 {
		return nil, errors.New("injected read failure")
	}
	return s.Memory.Read(ctx, fromPosition, limit)
}

func TestProjectorReadFaultRecovery(t *testing.T) {
	ctx := context.Background()
	memory := newProjectionStore(t, projectionEnvelope("fault-1"))
	store := &faultReadStore{Memory: memory}
	store.failures.Store(1)
	projector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projector.RunOnce(ctx); err == nil {
		t.Fatal("expected injected read failure")
	}
	if processed, err := projector.RunOnce(ctx); err != nil || processed != 1 {
		t.Fatalf("recovered processed=%d err=%v", processed, err)
	}
}
