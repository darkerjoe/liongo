// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector option validation and worker status error tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ops/admin"
)

type emptyNameProjection struct{}

func (emptyNameProjection) Name() string                                       { return " " }
func (emptyNameProjection) Apply(context.Context, core.Db, event.Record) error { return nil }

type noLeaseCheckpoints struct{}

func (noLeaseCheckpoints) Load(context.Context, string) (int64, error) { return 0, nil }
func (noLeaseCheckpoints) Save(context.Context, core.Db, string, int64, string) error {
	return nil
}
func (noLeaseCheckpoints) Rewind(context.Context, string, int64) error { return nil }
func (noLeaseCheckpoints) Reset(context.Context, string) error         { return nil }

type failingCheckpoints struct{}

func (failingCheckpoints) Load(context.Context, string) (int64, error) {
	return 0, errors.New("load failed")
}
func (failingCheckpoints) Save(context.Context, core.Db, string, int64, string) error {
	return nil
}
func (failingCheckpoints) Rewind(context.Context, string, int64) error { return nil }
func (failingCheckpoints) Reset(context.Context, string) error         { return nil }

func TestNewProjectorValidation(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("e1"))
	valid := Options{
		Store: store, Projection: newTestProjection(), Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	}
	if _, err := NewProjector(Options{}); err == nil || !strings.Contains(err.Error(), "event store is nil") {
		t.Fatalf("nil store error=%v", err)
	}
	noProjection := valid
	noProjection.Projection = nil
	if _, err := NewProjector(noProjection); err == nil || !strings.Contains(err.Error(), "projection is nil") {
		t.Fatalf("nil projection error=%v", err)
	}
	emptyName := valid
	emptyName.Projection = emptyNameProjection{}
	if _, err := NewProjector(emptyName); err == nil || !strings.Contains(err.Error(), "projection name is empty") {
		t.Fatalf("empty name error=%v", err)
	}
	noCheckpoints := valid
	noCheckpoints.Checkpoints = nil
	if _, err := NewProjector(noCheckpoints); err == nil || !strings.Contains(err.Error(), "checkpoint store is nil") {
		t.Fatalf("nil checkpoints error=%v", err)
	}
	noLease := valid
	noLease.Checkpoints = noLeaseCheckpoints{}
	noLease.LeaseTTL = time.Minute
	if _, err := NewProjector(noLease); err == nil || !strings.Contains(err.Error(), "do not support leases") {
		t.Fatalf("lease support error=%v", err)
	}
	badPolicy := valid
	badPolicy.FailurePolicy = FailurePolicy(99)
	if _, err := NewProjector(badPolicy); !errors.Is(err, ErrInvalidFailurePolicy) {
		t.Fatalf("invalid policy error=%v", err)
	}
	noFailureStore := valid
	noFailureStore.FailurePolicy = FailurePolicyContinue
	if _, err := NewProjector(noFailureStore); err == nil || !strings.Contains(err.Error(), "requires a failure store") {
		t.Fatalf("continue without failures error=%v", err)
	}
	if _, err := NewProjector(valid); err != nil {
		t.Fatalf("valid projector error=%v", err)
	}

	if _, err := NewRunner(); err == nil {
		t.Fatal("empty runner should fail")
	}
	if _, err := NewRunner(nil); err == nil {
		t.Fatal("nil projector runner should fail")
	}
	projector, err := NewProjector(valid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewRunner(projector); err != nil {
		t.Fatalf("valid runner error=%v", err)
	}
	if err := (&Runner{}).Run(context.Background()); err == nil {
		t.Fatal("empty runner Run should fail")
	}
	if err := projector.Reset(nil); err != nil {
		t.Fatalf("Reset(nil) error=%v", err)
	}
	var nilProjector *Projector
	if _, err := nilProjector.Status(context.Background()); !errors.Is(err, ErrProjectionNotRebuildable) {
		t.Fatalf("nil projector status error=%v", err)
	}
}

func TestProjectorRebuildLeaseNotAcquired(t *testing.T) {
	checkpoints := NewMemoryCheckpoints()
	if ok, err := checkpoints.Claim(context.Background(), "test-projection", "another-owner", time.Minute); err != nil || !ok {
		t.Fatalf("claim ok=%v err=%v", ok, err)
	}
	projector, err := NewProjector(Options{
		Store: newProjectionStore(t, projectionEnvelope("e1")), Projection: newTestProjection(),
		Checkpoints: checkpoints, BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond, LeaseTTL: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := projector.Rebuild(context.Background()); !errors.Is(err, ErrLeaseNotAcquired) {
		t.Fatalf("rebuild lease error=%v", err)
	}
}

func TestWorkerStatusAndAdminHealthErrorPaths(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("e1"))
	failingProjector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: failingCheckpoints{},
		BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{failingProjector}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/status", "/healthz"} {
		recorder := httptest.NewRecorder()
		worker.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("path=%s status=%d body=%s", path, recorder.Code, recorder.Body.String())
		}
	}
	registry := admin.NewRegistry()
	if err := worker.RegisterAdmin(registry); err != nil {
		t.Fatal(err)
	}
	handler := registry.Handler(admin.HandlerOptions{})
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if health.Code != http.StatusOK || !strings.Contains(health.Body.String(), "load failed") {
		t.Fatalf("admin health code=%d body=%s", health.Code, health.Body.String())
	}
	status := httptest.NewRecorder()
	handler.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/admin/v1/status", nil))
	if status.Code != http.StatusInternalServerError {
		t.Fatalf("admin status code=%d body=%s", status.Code, status.Body.String())
	}

	failures := NewMemoryFailures()
	if err := failures.Record(context.Background(), nil, Failure{Projection: "test-projection", Position: 1, EventID: "e1", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	unhealthyProjector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: NewMemoryCheckpoints(), Failures: failures,
		BatchSize: 1, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	unhealthyWorker, err := NewWorkerWithOptions([]*Projector{unhealthyProjector}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	unhealthyRegistry := admin.NewRegistry()
	if err := unhealthyWorker.RegisterAdmin(unhealthyRegistry); err != nil {
		t.Fatal(err)
	}
	unhealthy := httptest.NewRecorder()
	unhealthyRegistry.Handler(admin.HandlerOptions{}).ServeHTTP(unhealthy, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if unhealthy.Code != http.StatusOK || !strings.Contains(unhealthy.Body.String(), "projection failures") {
		t.Fatalf("unhealthy admin code=%d body=%s", unhealthy.Code, unhealthy.Body.String())
	}
}
