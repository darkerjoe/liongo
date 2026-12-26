// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector runner lifecycle tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

func TestRunnerGracefulStop(t *testing.T) {
	store := eventstore.NewMemory()
	checkpoints := NewMemoryCheckpoints()
	projectorA, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	projectorB, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	runner, err := NewRunner(projectorA, projectorB)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runner returned %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runner did not stop")
	}
}
