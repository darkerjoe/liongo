// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection branch and error path coverage tests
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

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/internal/db/memory"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

type errProjection struct {
	name string
	err  error
}

func (p errProjection) Name() string { return p.name }
func (p errProjection) Apply(context.Context, core.Db, event.Record) error {
	return p.err
}

type positionErrorStore struct{ *eventstore.Memory }

func (positionErrorStore) LatestPosition(context.Context) (int64, error) {
	return 0, errors.New("latest position failed")
}

type countErrorFailures struct{}

func (countErrorFailures) Record(context.Context, core.Db, Failure) error { return nil }
func (countErrorFailures) List(context.Context, string, int) ([]Failure, error) {
	return nil, nil
}
func (countErrorFailures) Clear(context.Context, string, int64) error { return nil }
func (countErrorFailures) Count(context.Context, string) (int64, error) {
	return 0, errors.New("count failed")
}

type simpleFailureStore struct{}

func (simpleFailureStore) Record(context.Context, core.Db, Failure) error { return nil }
func (simpleFailureStore) List(context.Context, string, int) ([]Failure, error) {
	return nil, nil
}
func (simpleFailureStore) Clear(context.Context, string, int64) error { return nil }

func TestProjectionApplyAndStatusBranches(t *testing.T) {
	ctx := context.Background()
	db, err := memory.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	dbProjector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), DB: db, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if processed, err := dbProjector.RunOnce(ctx); err != nil || processed != 1 {
		t.Fatalf("db projection processed=%d err=%v", processed, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := dbProjector.applyWithRetry(canceled, event.Record{Position: 1}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled apply error=%v", err)
	}

	leaseProjector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: errProjection{name: "lease", err: ErrLeaseLost},
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := leaseProjector.RunOnce(ctx); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("lease lost error=%v", err)
	}
	recordFailProjector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: errProjection{name: "record", err: errors.New("boom")},
		Checkpoints: NewMemoryCheckpoints(), Failures: countErrorFailures{}, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := recordFailProjector.RunOnce(ctx); err == nil {
		t.Fatal("failure record error should surface")
	}

	statusProjector, err := NewProjector(Options{
		Store: positionErrorStore{Memory: newProjectionStore(t, projectionEnvelope("e1"))}, Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statusProjector.Status(ctx); err == nil {
		t.Fatal("status latest position error should surface")
	}
	countProjector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), Failures: countErrorFailures{}, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := countProjector.Status(ctx); err == nil {
		t.Fatal("status failure count error should surface")
	}
	if _, err := dbProjector.Status(nil); err != nil {
		t.Fatalf("status with nil context error=%v", err)
	}
	if statuses, err := (*Runner)(nil).Status(ctx); err != nil || statuses != nil {
		t.Fatalf("nil runner status=%v err=%v", statuses, err)
	}
}

func TestProjectionSQLiteNilContextDefaults(t *testing.T) {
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
	checkpoints, err := NewSQLiteCheckpoints(db, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := checkpoints.Load(nil, "p"); err != nil {
		t.Fatalf("load nil context error=%v", err)
	}
	if err := checkpoints.Save(nil, nil, "p", 1, ""); err != nil {
		t.Fatalf("save nil context error=%v", err)
	}
	if err := checkpoints.Rewind(nil, "p", 1); err != nil {
		t.Fatalf("rewind nil context error=%v", err)
	}
	if ok, err := checkpoints.Claim(nil, "p", "owner", time.Minute); err != nil || !ok {
		t.Fatalf("claim nil context ok=%v err=%v", ok, err)
	}
	if err := checkpoints.Release(nil, "p", "owner"); err != nil {
		t.Fatalf("release nil context error=%v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := checkpoints.Save(canceled, nil, "p", 1, "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("owner save canceled error=%v", err)
	}

	failures, err := NewSQLiteFailures(db, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := failures.Record(nil, nil, Failure{Projection: "p", Position: 1, EventID: "e", Attempts: 1}); err != nil {
		t.Fatalf("record nil context error=%v", err)
	}
	if _, err := failures.List(nil, "p", 0); err != nil {
		t.Fatalf("list nil context error=%v", err)
	}
	if err := failures.Clear(nil, "p", 1); err != nil {
		t.Fatalf("clear nil context error=%v", err)
	}
	if _, err := failures.Count(nil, "p"); err != nil {
		t.Fatalf("count nil context error=%v", err)
	}
	if err := failures.ClearAll(nil, "p"); err != nil {
		t.Fatalf("clear all nil context error=%v", err)
	}
}

func TestProjectionWorkerGuardBranches(t *testing.T) {
	projector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewWorkerWithOptions(nil, WorkerOptions{}); err == nil {
		t.Fatal("worker without projectors should fail")
	}
	var nilWorker *Worker
	if err := nilWorker.Run(nil); err == nil {
		t.Fatal("nil worker Run should fail")
	}
	autoWorker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{DisableHTTP: true, AutoReplay: true})
	if err != nil {
		t.Fatal(err)
	}
	if autoWorker.autoReplayWait != 5*time.Second {
		t.Fatalf("default auto replay wait=%v", autoWorker.autoReplayWait)
	}
	if err := autoWorker.PerformMaintenance(nil, "rebuild", "test-projection"); err == nil {
		t.Fatal("maintenance on non-running worker should fail")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	autoWorker.mu.Lock()
	autoWorker.running = true
	autoWorker.mu.Unlock()
	if err := autoWorker.PerformMaintenance(canceled, "rebuild", "test-projection"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled maintenance error=%v", err)
	}

	metricsHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Metrics", "yes")
	})
	metricWorker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{DisableHTTP: true, MetricsHandler: metricsHandler})
	if err != nil {
		t.Fatal(err)
	}
	metricsRecorder := httptest.NewRecorder()
	metricWorker.Handler().ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsRecorder.Header().Get("X-Metrics") != "yes" {
		t.Fatal("metrics handler was not mounted")
	}

	forbiddenWorker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{
		DisableHTTP: true,
		AdminAuthorizer: AdminAuthorizerFunc(func(context.Context, *http.Request) (AdminIdentity, error) {
			return AdminIdentity{}, ErrAdminForbidden
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	forbidden := httptest.NewRecorder()
	forbiddenWorker.Handler().ServeHTTP(forbidden, httptest.NewRequest(http.MethodPost, "/rebuild", strings.NewReader(`{"projection":"test-projection"}`)))
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("forbidden maintenance code=%d", forbidden.Code)
	}

	clearProjector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: NewMemoryCheckpoints(), Failures: simpleFailureStore{}, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	clearWorker, err := NewWorkerWithOptions([]*Projector{clearProjector}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := clearWorker.maintenanceOp(context.Background(), maintenanceRequest{kind: "clear_failures", name: "test-projection"}); err == nil {
		t.Fatal("clear failures without clearer should fail")
	}

	failingProjector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: errProjection{name: "failing", err: errors.New("boom")},
		Checkpoints: NewMemoryCheckpoints(), BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	failingWorker, err := NewWorkerWithOptions([]*Projector{failingProjector}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := failingWorker.Run(nil); err == nil {
		t.Fatal("worker should return projector error")
	}
}
