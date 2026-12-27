// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection worker auto-replay and rebuild-on-start tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
)

type nonRebuilderProjection struct{}

func (nonRebuilderProjection) Name() string { return "plain-projection" }

func (nonRebuilderProjection) Apply(context.Context, core.Db, event.Record) error { return nil }

func TestWorkerAutoReplayRecoversProjectionFailure(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("e1"))
	checkpoints := NewMemoryCheckpoints()
	failures := NewMemoryFailures()
	projection := newTestProjection()
	projection.fail = 1
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: checkpoints, Failures: failures,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond, PollInterval: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{
		DisableHTTP: true, AutoReplay: true, AutoReplayDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()

	deadline := time.Now().Add(5 * time.Second)
	for {
		if position, _ := checkpoints.Load(ctx, "test-projection"); position == 1 {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("auto replay did not process the failed event")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("worker shutdown error=%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not stop")
	}
}

func TestWorkerAutoReplayWithoutFailureStore(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("e1"))
	projection := newTestProjection()
	projection.fail = 1
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond, PollInterval: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{
		DisableHTTP: true, AutoReplay: true, AutoReplayDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- worker.Run(context.Background()) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("worker should fail when auto replay has no failure store")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not stop")
	}
}

func TestWorkerRebuildAll(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("e1"))
	rebuildable, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{rebuildable}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := worker.rebuildAll(context.Background()); err != nil {
		t.Fatalf("rebuildAll success error=%v", err)
	}

	plain, err := NewProjector(Options{
		Store: store, Projection: nonRebuilderProjection{}, Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	plainWorker, err := NewWorkerWithOptions([]*Projector{plain}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := plainWorker.rebuildAll(context.Background()); !errors.Is(err, ErrProjectionNotRebuildable) {
		t.Fatalf("non-rebuildable error=%v", err)
	}
}
