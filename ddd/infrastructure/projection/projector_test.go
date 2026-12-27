// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector checkpoint/retry/replay tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

type testProjection struct {
	mu       sync.Mutex
	fail     int
	calls    int
	seen     map[string]int
	seenLive map[string]bool
}

func newTestProjection() *testProjection {
	return &testProjection{seen: make(map[string]int), seenLive: make(map[string]bool)}
}

func (p *testProjection) Name() string { return "test-projection" }

func (p *testProjection) Clear(context.Context, core.Db) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.seen = make(map[string]int)
	p.seenLive = make(map[string]bool)
	return nil
}

func (p *testProjection) Apply(_ context.Context, _ core.Db, record event.Record) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.fail > 0 {
		p.fail--
		return errors.New("injected projection failure")
	}
	if p.seenLive[record.ID] {
		return nil
	}
	p.seenLive[record.ID] = true
	p.seen[record.ID]++
	return nil
}

func newProjectionStore(t *testing.T, envelopes ...event.Envelope) *eventstore.Memory {
	t.Helper()
	store := eventstore.NewMemory()
	if _, err := store.Append(context.Background(), nil, "root:task:task-1", 0, envelopes); err != nil {
		t.Fatal(err)
	}
	return store
}

func projectionEnvelope(id string) event.Envelope {
	return event.Envelope{
		ID: id, Type: "task.created", SchemaVersion: 1,
		RootID: "task-1", RootType: "task", RootVersion: 1,
		OccurredAt: time.Now().UTC(), Payload: json.RawMessage(`{"id":"task-1"}`),
	}
}

func TestProjectorRunOnceAndCheckpoint(t *testing.T) {
	ctx := context.Background()
	store := newProjectionStore(t, projectionEnvelope("e1"), projectionEnvelope("e2"))
	checkpoints := NewMemoryCheckpoints()
	projection := newTestProjection()
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 2, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	processed, err := projector.RunOnce(ctx)
	if err != nil || processed != 2 {
		t.Fatalf("processed=%d err=%v", processed, err)
	}
	if pos, _ := checkpoints.Load(ctx, projection.Name()); pos != 2 {
		t.Fatalf("checkpoint=%d, want 2", pos)
	}
	if projection.seen["e1"] != 1 || projection.seen["e2"] != 1 {
		t.Fatalf("projection state=%v", projection.seen)
	}
	if processed, err := projector.RunOnce(ctx); err != nil || processed != 0 {
		t.Fatalf("second run processed=%d err=%v", processed, err)
	}
}

func TestProjectorReportMetrics(t *testing.T) {
	ctx := context.Background()
	store := newProjectionStore(t, projectionEnvelope("e1"), projectionEnvelope("e2"))
	checkpoints := NewMemoryCheckpoints()
	metrics := &recordingMetrics{gauges: make(map[string]float64)}
	projector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
		Metrics: metrics, BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projector.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if err := projector.ReportMetrics(ctx); err != nil {
		t.Fatal(err)
	}
	if metrics.gauges["liongo_projection_lag"] != 0 || metrics.gauges["liongo_projection_checkpoint_position"] != 2 || metrics.gauges["liongo_projection_healthy"] != 1 {
		t.Fatalf("metrics=%v", metrics.gauges)
	}
}

func TestProjectorLeaseOnlyOneConsumer(t *testing.T) {
	ctx := context.Background()
	store := newProjectionStore(t, projectionEnvelope("e1"))
	checkpoints := NewMemoryCheckpoints()
	projectors := make([]*Projector, 2)
	for i := range projectors {
		projector, err := NewProjector(Options{
			Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
			BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond, LeaseTTL: time.Minute,
			Owner: fmt.Sprintf("lease-test-%d", i),
		})
		if err != nil {
			t.Fatal(err)
		}
		projectors[i] = projector
	}
	var wg sync.WaitGroup
	counts := make([]int, 2)
	errs := make([]error, 2)
	for i := range projectors {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			counts[index], errs[index] = projectors[index].RunOnce(ctx)
		}(i)
	}
	wg.Wait()
	total := 0
	for i := range counts {
		if errs[i] != nil {
			t.Fatalf("projector %d err=%v", i, errs[i])
		}
		total += counts[i]
	}
	if total != 1 {
		t.Fatalf("total processed=%d, want 1", total)
	}
}

type recordingMetrics struct {
	mu     sync.Mutex
	gauges map[string]float64
}

func (m *recordingMetrics) Counter(string, int64, map[string]string)     {}
func (m *recordingMetrics) Histogram(string, float64, map[string]string) {}
func (m *recordingMetrics) Gauge(name string, value float64, _ map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gauges[name] = value
}

func TestProjectorRebuildAndStatus(t *testing.T) {
	ctx := context.Background()
	store := newProjectionStore(t, projectionEnvelope("e1"), projectionEnvelope("e2"))
	checkpoints := NewMemoryCheckpoints()
	projection := newTestProjection()
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if processed, err := projector.RunOnce(ctx); err != nil || processed != 2 {
		t.Fatalf("processed=%d err=%v", processed, err)
	}
	status, err := projector.Status(ctx)
	if err != nil || status.Checkpoint != 2 || status.LatestPosition != 2 || status.Lag != 0 {
		t.Fatalf("status=%+v err=%v", status, err)
	}
	if err := projector.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	if pos, _ := checkpoints.Load(ctx, projection.Name()); pos != 0 {
		t.Fatalf("checkpoint after rebuild=%d, want 0", pos)
	}
	if len(projection.seen) != 0 {
		t.Fatalf("read model not cleared: %v", projection.seen)
	}
	if processed, err := projector.RunOnce(ctx); err != nil || processed != 2 {
		t.Fatalf("replay processed=%d err=%v", processed, err)
	}
}

func TestProjectorContinueOnFailure(t *testing.T) {
	ctx := context.Background()
	store := newProjectionStore(t, projectionEnvelope("e1"), projectionEnvelope("e2"))
	checkpoints := NewMemoryCheckpoints()
	projection := newTestProjection()
	projection.fail = 1
	failures := NewMemoryFailures()
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: checkpoints, Failures: failures,
		FailurePolicy: FailurePolicyContinue, BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	processed, err := projector.RunOnce(ctx)
	if err != nil || processed != 2 {
		t.Fatalf("first run processed=%d err=%v", processed, err)
	}
	if pos, _ := checkpoints.Load(ctx, projection.Name()); pos != 2 {
		t.Fatalf("checkpoint after skipped failure=%d, want 2", pos)
	}
	if list, _ := failures.List(ctx, projection.Name(), 10); len(list) != 1 || list[0].EventID != "e1" {
		t.Fatalf("failures=%+v", list)
	}
	if processed, err := projector.RunOnce(ctx); err != nil || processed != 0 {
		t.Fatalf("second run processed=%d err=%v", processed, err)
	}
	if projection.seen["e2"] != 1 {
		t.Fatalf("projection state=%v", projection.seen)
	}
}

func TestProjectorRetriesAndKeepsCheckpointOnFailure(t *testing.T) {
	ctx := context.Background()
	store := newProjectionStore(t, projectionEnvelope("e1"))
	checkpoints := NewMemoryCheckpoints()
	projection := newTestProjection()
	projection.fail = 1
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 2, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	processed, err := projector.RunOnce(ctx)
	if err != nil || processed != 1 {
		t.Fatalf("retry processed=%d err=%v", processed, err)
	}
	if pos, _ := checkpoints.Load(ctx, projection.Name()); pos != 1 {
		t.Fatalf("checkpoint=%d, want 1", pos)
	}

	store2 := newProjectionStore(t, projectionEnvelope("e3"))
	checkpoints2 := NewMemoryCheckpoints()
	projection2 := newTestProjection()
	projection2.fail = 1
	failures := NewMemoryFailures()
	projector2, err := NewProjector(Options{
		Store: store2, Projection: projection2, Checkpoints: checkpoints2, Failures: failures,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projector2.RunOnce(ctx); !errors.Is(err, ErrProjectionFailed) {
		t.Fatalf("failure error=%v", err)
	}
	if pos, _ := checkpoints2.Load(ctx, projection2.Name()); pos != 0 {
		t.Fatalf("checkpoint after failure=%d, want 0", pos)
	}
	if list, _ := failures.List(ctx, projection2.Name(), 10); len(list) != 1 || list[0].EventID != "e3" {
		t.Fatalf("failures=%+v", list)
	}
	if position, err := projector2.ReplayFailure(ctx); err != nil || position != 0 {
		t.Fatalf("replay position=%d err=%v", position, err)
	}
	if processed, err := projector2.RunOnce(ctx); err != nil || processed != 1 {
		t.Fatalf("replay processed=%d err=%v", processed, err)
	}
	if list, _ := failures.List(ctx, projection2.Name(), 10); len(list) != 0 {
		t.Fatalf("failure record should be cleared after success, got %+v", list)
	}
}

func TestProjectorResetReplays(t *testing.T) {
	ctx := context.Background()
	store := newProjectionStore(t, projectionEnvelope("e1"), projectionEnvelope("e2"))
	checkpoints := NewMemoryCheckpoints()
	projection := newTestProjection()
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projector.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	projection.seenLive = make(map[string]bool)
	projection.seen = make(map[string]int)
	if err := projector.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := projector.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if projection.seen["e1"] != 1 || projection.seen["e2"] != 1 {
		t.Fatalf("replayed state=%v", projection.seen)
	}
}
