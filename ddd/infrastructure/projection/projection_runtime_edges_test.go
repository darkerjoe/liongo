// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection store edges, replay recovery and worker helper tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/internal/db/sqlite"
	"github.com/darkerjoe/liongo/ops/admin"
)

func TestMemoryCheckpointEdges(t *testing.T) {
	ctx := context.Background()
	checkpoints := NewMemoryCheckpoints()
	if err := checkpoints.Save(ctx, nil, "p", -1, ""); !errors.Is(err, ErrInvalidPosition) {
		t.Fatalf("negative save error=%v", err)
	}
	if ok, err := checkpoints.Claim(ctx, "p", "", time.Minute); ok || !errors.Is(err, ErrInvalidLease) {
		t.Fatalf("empty owner claim ok=%v err=%v", ok, err)
	}
	if ok, err := checkpoints.Claim(ctx, "p", "owner", 0); ok || !errors.Is(err, ErrInvalidLease) {
		t.Fatalf("zero ttl claim ok=%v err=%v", ok, err)
	}
	if ok, err := checkpoints.Claim(ctx, "p", "owner-a", time.Minute); err != nil || !ok {
		t.Fatalf("claim owner-a ok=%v err=%v", ok, err)
	}
	if ok, err := checkpoints.Claim(ctx, "p", "owner-b", time.Minute); err != nil || ok {
		t.Fatalf("claim owner-b ok=%v err=%v", ok, err)
	}
	if err := checkpoints.Save(ctx, nil, "p", 3, "owner-b"); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("wrong owner save error=%v", err)
	}
	if err := checkpoints.Save(ctx, nil, "p", 3, "owner-a"); err != nil {
		t.Fatal(err)
	}
	checkpoints.mu.Lock()
	checkpoints.items["p"].until = time.Now().Add(-time.Second)
	checkpoints.mu.Unlock()
	if ok, err := checkpoints.Claim(ctx, "p", "owner-b", time.Minute); err != nil || !ok {
		t.Fatalf("expired lease claim ok=%v err=%v", ok, err)
	}
	if err := checkpoints.RewindTx(ctx, nil, "p", 2); err != nil {
		t.Fatal(err)
	}
	if position, err := checkpoints.Load(ctx, "p"); err != nil || position != 2 {
		t.Fatalf("position=%d err=%v", position, err)
	}
	if err := checkpoints.Reset(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if position, err := checkpoints.Load(ctx, "p"); err != nil || position != 0 {
		t.Fatalf("reset position=%d err=%v", position, err)
	}
	if err := checkpoints.Rewind(ctx, "p", -1); !errors.Is(err, ErrInvalidPosition) {
		t.Fatalf("negative rewind error=%v", err)
	}
	if err := checkpoints.Release(ctx, "p", "owner-b"); err != nil {
		t.Fatal(err)
	}
	// Releasing a key that does not exist is a no-op.
	if err := checkpoints.Release(ctx, "missing", "owner"); err != nil {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := checkpoints.Load(cancelled, "p"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled load error=%v", err)
	}
	if err := checkpoints.Save(cancelled, nil, "p", 1, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled save error=%v", err)
	}
	if err := checkpoints.Rewind(cancelled, "p", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled rewind error=%v", err)
	}
	if ok, err := checkpoints.Claim(cancelled, "p", "owner", time.Minute); ok || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled claim ok=%v err=%v", ok, err)
	}
	if err := checkpoints.Release(cancelled, "p", "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled release error=%v", err)
	}
}

func TestMemoryFailureEdges(t *testing.T) {
	ctx := context.Background()
	failures := NewMemoryFailures()
	if err := failures.Record(ctx, nil, Failure{}); !errors.Is(err, ErrInvalidFailure) {
		t.Fatalf("invalid failure error=%v", err)
	}
	for _, position := range []int64{2, 1} {
		if err := failures.Record(ctx, nil, Failure{Projection: "p", Position: position, EventID: "e", Attempts: 1, Error: "boom"}); err != nil {
			t.Fatal(err)
		}
	}
	items, err := failures.List(ctx, "p", 1)
	if err != nil || len(items) != 1 || items[0].Position != 1 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	if count, err := failures.Count(ctx, "p"); err != nil || count != 2 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if err := failures.ClearAll(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if count, err := failures.Count(ctx, "p"); err != nil || count != 0 {
		t.Fatalf("count after clear=%d err=%v", count, err)
	}
	if err := failures.Record(ctx, nil, Failure{Projection: "p", Position: 1, EventID: "e", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	if err := failures.Clear(ctx, "p", 1); err != nil {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := failures.Record(cancelled, nil, Failure{Projection: "p", Position: 1, EventID: "e", Attempts: 1}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled record error=%v", err)
	}
	if _, err := failures.List(cancelled, "p", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled list error=%v", err)
	}
	if _, err := failures.Count(cancelled, "p"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled count error=%v", err)
	}
	if err := failures.ClearAll(cancelled, "p"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled clear all error=%v", err)
	}
}

func TestSQLiteCheckpointAndFailureEdges(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "projection.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.DB().Exec(sqliteCheckpointDDL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(sqliteFailureDDL); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSQLiteCheckpoints(nil, ""); err == nil {
		t.Fatal("nil db checkpoints should fail")
	}
	if _, err := NewSQLiteCheckpoints(db, "bad table"); err == nil {
		t.Fatal("invalid checkpoint table should fail")
	}
	if _, err := NewSQLiteFailures(nil, ""); err == nil {
		t.Fatal("nil db failures should fail")
	}
	if _, err := NewSQLiteFailures(db, "bad table"); err == nil {
		t.Fatal("invalid failure table should fail")
	}
	checkpoints, err := NewSQLiteCheckpoints(db, "ddd_projection_checkpoints")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if ok, err := checkpoints.Claim(ctx, "p", "", time.Minute); ok || !errors.Is(err, ErrInvalidLease) {
		t.Fatalf("empty owner claim ok=%v err=%v", ok, err)
	}
	if err := checkpoints.Save(ctx, nil, "p", -1, ""); !errors.Is(err, ErrInvalidPosition) {
		t.Fatalf("negative save error=%v", err)
	}
	if err := checkpoints.Save(ctx, nil, "p", 5, ""); err != nil {
		t.Fatal(err)
	}
	if err := checkpoints.Rewind(ctx, "p", 4); err != nil {
		t.Fatal(err)
	}
	if position, err := checkpoints.Load(ctx, "p"); err != nil || position != 4 {
		t.Fatalf("position=%d err=%v", position, err)
	}
	if err := checkpoints.RewindTx(ctx, nil, "p", 3); err != nil {
		t.Fatal(err)
	}
	if err := checkpoints.Reset(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if err := checkpoints.Release(ctx, "p", "owner"); err != nil {
		t.Fatalf("release missing owner error=%v", err)
	}
	if err := checkpoints.Save(ctx, nil, "p", 1, "owner"); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("save without lease error=%v", err)
	}

	failures, err := NewSQLiteFailures(db, "ddd_projection_failures")
	if err != nil {
		t.Fatal(err)
	}
	if err := failures.Record(ctx, nil, Failure{}); !errors.Is(err, ErrInvalidFailure) {
		t.Fatalf("invalid failure error=%v", err)
	}
	for _, position := range []int64{1, 2} {
		if err := failures.Record(ctx, nil, Failure{Projection: "p", Position: position, EventID: "e", Attempts: 1, Error: "boom"}); err != nil {
			t.Fatal(err)
		}
	}
	if count, err := failures.Count(ctx, "p"); err != nil || count != 2 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	if list, err := failures.List(ctx, "p", 1); err != nil || len(list) != 1 {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	if err := failures.Clear(ctx, "p", 1); err != nil {
		t.Fatal(err)
	}
	if count, err := failures.Count(ctx, "p"); err != nil || count != 1 {
		t.Fatalf("count after clear=%d err=%v", count, err)
	}
	if err := failures.ClearAll(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if count, err := failures.Count(ctx, "p"); err != nil || count != 0 {
		t.Fatalf("count after clear all=%d err=%v", count, err)
	}
}

func TestReplayFailureEdges(t *testing.T) {
	ctx := context.Background()
	checkpoints := NewMemoryCheckpoints()
	failures := NewMemoryFailures()
	if _, err := ReplayFailure(ctx, nil, failures, "p"); err == nil {
		t.Fatal("nil checkpoints should fail")
	}
	if _, err := ReplayFailure(ctx, checkpoints, nil, "p"); err == nil {
		t.Fatal("nil failures should fail")
	}
	if _, err := ReplayFailure(ctx, checkpoints, failures, "p"); !errors.Is(err, ErrNoFailure) {
		t.Fatalf("no failures error=%v", err)
	}
	if err := failures.Record(ctx, nil, Failure{Projection: "bad", Position: 0, EventID: "e", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := ReplayFailure(ctx, checkpoints, failures, "bad"); !errors.Is(err, ErrInvalidFailure) {
		t.Fatalf("invalid failure error=%v", err)
	}
	if err := failures.Record(ctx, nil, Failure{Projection: "good", Position: 5, EventID: "e", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	position, err := ReplayFailure(ctx, checkpoints, failures, "good")
	if err != nil || position != 4 {
		t.Fatalf("position=%d err=%v", position, err)
	}
	if got, _ := checkpoints.Load(ctx, "good"); got != 4 {
		t.Fatalf("checkpoint=%d, want 4", got)
	}
	var nilProjector *Projector
	if _, err := nilProjector.ReplayFailure(ctx); err == nil {
		t.Fatal("nil projector should fail")
	}
}

func TestWorkerHelperEdges(t *testing.T) {
	if err := waitContext(context.Background(), 0); err != nil {
		// A positive context without cancellation and zero duration returns its
		// (nil) error.
		t.Fatalf("zero duration error=%v", err)
	}
	if err := waitContext(context.Background(), time.Millisecond); err != nil {
		t.Fatalf("short wait error=%v", err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitContext(cancelled, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled wait error=%v", err)
	}
	if err := waitContext(cancelled, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled zero wait error=%v", err)
	}

	failures := NewMemoryFailures()
	checkpoints := NewMemoryCheckpoints()
	projector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: checkpoints, Failures: failures, BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := worker.replayAnyFailure(ctx); !errors.Is(err, ErrNoFailure) {
		t.Fatalf("no failure replay error=%v", err)
	}
	if err := failures.Record(ctx, nil, Failure{Projection: "test-projection", Position: 3, EventID: "e", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	if err := worker.replayAnyFailure(ctx); err != nil {
		t.Fatalf("replay any failure error=%v", err)
	}
	if got, _ := checkpoints.Load(ctx, "test-projection"); got != 2 {
		t.Fatalf("rewound checkpoint=%d, want 2", got)
	}

	if err := worker.maintenanceOp(ctx, maintenanceRequest{kind: "rebuild", name: "missing"}); !errors.Is(err, ErrUnknownProjection) {
		t.Fatalf("unknown projection error=%v", err)
	}
	if err := worker.maintenanceOp(ctx, maintenanceRequest{kind: "unknown", name: "test-projection"}); err == nil || !strings.Contains(err.Error(), "unknown maintenance action") {
		t.Fatalf("unknown action error=%v", err)
	}
	if err := failures.Record(ctx, nil, Failure{Projection: "test-projection", Position: 1, EventID: "e", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	if err := worker.maintenanceOp(ctx, maintenanceRequest{kind: "clear_failures", name: "test-projection"}); err != nil {
		t.Fatalf("clear failures error=%v", err)
	}
	if count, _ := failures.Count(ctx, "test-projection"); count != 0 {
		t.Fatalf("failure count=%d, want 0", count)
	}
	if err := worker.Rebuild(ctx, "test-projection"); err == nil {
		t.Fatal("maintenance on a non-running worker should fail")
	}
	if err := worker.Replay(ctx, "test-projection"); err == nil {
		t.Fatal("replay on a non-running worker should fail")
	}
	if err := worker.ClearFailures(ctx, "test-projection"); err == nil {
		t.Fatal("clear on a non-running worker should fail")
	}
	var nilWorker *Worker
	if err := nilWorker.PerformMaintenance(ctx, "rebuild", "p"); err == nil {
		t.Fatal("nil worker should fail")
	}
	if err := nilWorker.Rebuild(ctx, "p"); err == nil {
		t.Fatal("nil worker rebuild should fail")
	}

	if err := nilWorker.RegisterAdmin(admin.NewRegistry()); err == nil {
		t.Fatal("nil worker register should fail")
	}
	if err := worker.RegisterAdmin(nil); err == nil {
		t.Fatal("nil registry register should fail")
	}
	if _, err := worker.projectorStatus(ctx, "missing"); !errors.Is(err, ErrUnknownProjection) {
		t.Fatalf("missing projection status error=%v", err)
	}

	registry := admin.NewRegistry()
	if err := worker.RegisterAdmin(registry); err != nil {
		t.Fatal(err)
	}
	handler := registry.Handler(admin.HandlerOptions{})
	status := httptest.NewRecorder()
	handler.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/admin/v1/status", nil))
	if status.Code != http.StatusOK || !strings.Contains(status.Body.String(), "test-projection") {
		t.Fatalf("admin status code=%d body=%s", status.Code, status.Body.String())
	}
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if health.Code != http.StatusOK || !strings.Contains(health.Body.String(), `"status":"healthy"`) {
		t.Fatalf("admin health code=%d body=%s", health.Code, health.Body.String())
	}
}
