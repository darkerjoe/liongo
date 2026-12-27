// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection HTTP, worker server and SQLite error tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/internal/db/memory"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

type failingRebuilderProjection struct{}

func (failingRebuilderProjection) Name() string { return "failing-rebuild" }
func (failingRebuilderProjection) Apply(context.Context, core.Db, event.Record) error {
	return nil
}
func (failingRebuilderProjection) Clear(context.Context, core.Db) error {
	return errors.New("clear failed")
}

func TestProjectionStatusHandlerEdges(t *testing.T) {
	nilHandler := NewStatusHandler(nil, nil)
	for _, path := range []string{"/status", "/healthz"} {
		recorder := httptest.NewRecorder()
		nilHandler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusServiceUnavailable {
			t.Fatalf("nil runner path=%s code=%d", path, recorder.Code)
		}
	}

	failing, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: failingCheckpoints{}, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	failingRunner, err := NewRunner(failing)
	if err != nil {
		t.Fatal(err)
	}
	failingHandler := NewStatusHandler(failingRunner, nil)
	for _, path := range []string{"/status", "/healthz"} {
		recorder := httptest.NewRecorder()
		failingHandler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("failing runner path=%s code=%d body=%s", path, recorder.Code, recorder.Body.String())
		}
	}

	failures := NewMemoryFailures()
	if err := failures.Record(context.Background(), nil, Failure{Projection: "test-projection", Position: 1, EventID: "e1", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	unhealthy, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), Failures: failures, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	healthyRunner, err := NewRunner(unhealthy)
	if err != nil {
		t.Fatal(err)
	}
	metrics := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Metrics", "yes")
	})
	handler := NewStatusHandler(healthyRunner, metrics)
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusServiceUnavailable || !strings.Contains(health.Body.String(), "degraded") {
		t.Fatalf("degraded health code=%d body=%s", health.Code, health.Body.String())
	}
	metricsRecorder := httptest.NewRecorder()
	handler.ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsRecorder.Header().Get("X-Metrics") != "yes" {
		t.Fatal("metrics handler was not mounted")
	}
}

func TestProjectionRebuildErrorEdges(t *testing.T) {
	var nilProjector *Projector
	if err := nilProjector.Rebuild(context.Background()); err == nil {
		t.Fatal("nil projector rebuild should fail")
	}
	clearFailure, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: failingRebuilderProjection{},
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := clearFailure.Rebuild(context.Background()); err == nil || !strings.Contains(err.Error(), "clear read model") {
		t.Fatalf("clear failure error=%v", err)
	}
	db, err := memory.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	notTransactional, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: noLeaseCheckpoints{}, DB: db, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := notTransactional.Rebuild(context.Background()); err == nil || !strings.Contains(err.Error(), "transactional rewind") {
		t.Fatalf("transactional rewind error=%v", err)
	}
}

func TestProjectionWorkerRunHTTPServer(t *testing.T) {
	projector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		worker.mu.Lock()
		running := worker.running
		worker.mu.Unlock()
		if running {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("worker did not start")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("worker shutdown error=%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not stop")
	}

	badWorker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{Addr: "bad addr"})
	if err != nil {
		t.Fatal(err)
	}
	if err := badWorker.Run(context.Background()); err == nil {
		t.Fatal("invalid server address should fail")
	}

	nonRebuilder, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: nonRebuilderProjection{},
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	rebuildWorker, err := NewWorkerWithOptions([]*Projector{nonRebuilder}, WorkerOptions{DisableHTTP: true, RebuildOnStart: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := rebuildWorker.Run(context.Background()); !errors.Is(err, ErrProjectionNotRebuildable) {
		t.Fatalf("rebuild on start error=%v", err)
	}
}

type projectionNoSQLExecutorDB struct {
	core.Db
	db *sql.DB
}

func (d projectionNoSQLExecutorDB) DB() *sql.DB { return d.db }

func TestProjectionSQLiteExecutorErrors(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "projection.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	wrapper := projectionNoSQLExecutorDB{Db: db, db: db.DB()}
	ctx := context.Background()
	checkpoints, err := NewSQLiteCheckpoints(wrapper, "ddd_projection_checkpoints")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := checkpoints.Load(ctx, "p"); err == nil {
		t.Fatal("checkpoint Load without executor should fail")
	}
	if err := checkpoints.Save(ctx, nil, "p", 1, ""); err == nil {
		t.Fatal("checkpoint Save without executor should fail")
	}
	if err := checkpoints.Rewind(ctx, "p", 1); err == nil {
		t.Fatal("checkpoint Rewind without executor should fail")
	}
	if _, err := checkpoints.Claim(ctx, "p", "owner", time.Minute); err == nil {
		t.Fatal("checkpoint Claim without executor should fail")
	}
	if err := checkpoints.Release(ctx, "p", "owner"); err == nil {
		t.Fatal("checkpoint Release without executor should fail")
	}
	failures, err := NewSQLiteFailures(wrapper, "ddd_projection_failures")
	if err != nil {
		t.Fatal(err)
	}
	failure := Failure{Projection: "p", Position: 1, EventID: "e", Attempts: 1}
	if err := failures.Record(ctx, nil, failure); err == nil {
		t.Fatal("failure Record without executor should fail")
	}
	if _, err := failures.List(ctx, "p", 1); err == nil {
		t.Fatal("failure List without executor should fail")
	}
	if err := failures.Clear(ctx, "p", 1); err == nil {
		t.Fatal("failure Clear without executor should fail")
	}
	if _, err := failures.Count(ctx, "p"); err == nil {
		t.Fatal("failure Count without executor should fail")
	}
	if err := failures.ClearAll(ctx, "p"); err == nil {
		t.Fatal("failure ClearAll without executor should fail")
	}
}

func TestProjectionWorkerMaintenanceAuditFailure(t *testing.T) {
	projector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{
		DisableHTTP: true,
		MaintenanceAuditor: MaintenanceAuditorFunc(func(context.Context, MaintenanceEvent) error {
			return errors.New("audit down")
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		worker.mu.Lock()
		running := worker.running
		worker.mu.Unlock()
		if running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("worker did not start")
		}
		time.Sleep(time.Millisecond)
	}
	recorder := httptest.NewRecorder()
	worker.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/rebuild", strings.NewReader(`{"projection":"test-projection"}`)))
	if recorder.Code != http.StatusInternalServerError || !strings.Contains(recorder.Body.String(), "audit down") {
		t.Fatalf("audit failure code=%d body=%s", recorder.Code, recorder.Body.String())
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("worker should stop after maintenance audit failure")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not stop")
	}
}

func TestProjectionWorkerHealthDegraded(t *testing.T) {
	failures := NewMemoryFailures()
	if err := failures.Record(context.Background(), nil, Failure{Projection: "test-projection", Position: 1, EventID: "e1", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	projector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), Failures: failures, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	worker.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusServiceUnavailable || !strings.Contains(recorder.Body.String(), "degraded") {
		t.Fatalf("degraded health code=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestSQLiteProjectionStoresCanceled(t *testing.T) {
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
	checkpoints, err := NewSQLiteCheckpoints(db, "ddd_projection_checkpoints")
	if err != nil {
		t.Fatal(err)
	}
	failures, err := NewSQLiteFailures(db, "ddd_projection_failures")
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := checkpoints.Load(canceled, "p"); !errors.Is(err, context.Canceled) {
		t.Fatalf("load error=%v", err)
	}
	if err := checkpoints.Save(canceled, nil, "p", 1, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("save error=%v", err)
	}
	if err := checkpoints.Rewind(canceled, "p", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("rewind error=%v", err)
	}
	if _, err := checkpoints.Claim(canceled, "p", "owner", time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("claim error=%v", err)
	}
	if err := checkpoints.Release(canceled, "p", "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("release error=%v", err)
	}
	failure := Failure{Projection: "p", Position: 1, EventID: "e", Attempts: 1}
	if err := failures.Record(canceled, nil, failure); !errors.Is(err, context.Canceled) {
		t.Fatalf("record error=%v", err)
	}
	if _, err := failures.List(canceled, "p", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("list error=%v", err)
	}
	if err := failures.Clear(canceled, "p", 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("clear error=%v", err)
	}
	if _, err := failures.Count(canceled, "p"); !errors.Is(err, context.Canceled) {
		t.Fatalf("count error=%v", err)
	}
	if err := failures.ClearAll(canceled, "p"); !errors.Is(err, context.Canceled) {
		t.Fatalf("clear all error=%v", err)
	}
}
