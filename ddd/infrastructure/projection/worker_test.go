// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection worker status/maintenance endpoint tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
)

func TestWorkerStatusAndHealth(t *testing.T) {
	store := eventstore.NewMemory()
	projector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorker([]*Projector{projector}, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/status", nil)
	recorder := httptest.NewRecorder()
	worker.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status code=%d", recorder.Code)
	}
	request = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder = httptest.NewRecorder()
	worker.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("health code=%d", recorder.Code)
	}
}

func TestWorkerMaintenanceAuthAndRebuild(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("e1"))
	projection := newTestProjection()
	checkpoints := NewMemoryCheckpoints()
	projector, err := NewProjector(Options{
		Store: store, Projection: projection, Checkpoints: checkpoints,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{Addr: "127.0.0.1:0", AdminToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/rebuild", strings.NewReader(`{"projection":"test-projection"}`))
	recorder := httptest.NewRecorder()
	worker.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized code=%d", recorder.Code)
	}
	request = httptest.NewRequest(http.MethodPost, "/rebuild", strings.NewReader(`{"projection":"test-projection"}`))
	request.Header.Set("X-Admin-Token", "secret")
	recorder = httptest.NewRecorder()
	worker.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("not-running code=%d", recorder.Code)
	}
	if err := worker.maintenanceOp(context.Background(), maintenanceRequest{kind: "rebuild", name: "test-projection"}); err != nil {
		t.Fatal(err)
	}
	if pos, _ := checkpoints.Load(context.Background(), projection.Name()); pos != 0 {
		t.Fatalf("checkpoint=%d, want 0", pos)
	}
}
