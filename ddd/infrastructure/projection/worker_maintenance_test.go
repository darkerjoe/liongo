// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection worker HTTP maintenance route tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWorkerMaintenanceRoutesWhileRunning(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("e1"))
	checkpoints := NewMemoryCheckpoints()
	failures := NewMemoryFailures()
	projector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: checkpoints,
		Failures: failures, BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
		PollInterval: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{DisableHTTP: true, AdminToken: "secret"})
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

	handler := worker.Handler()
	method := httptest.NewRecorder()
	handler.ServeHTTP(method, httptest.NewRequest(http.MethodGet, "/rebuild", nil))
	if method.Code != http.StatusMethodNotAllowed || method.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("method code=%d allow=%q", method.Code, method.Header().Get("Allow"))
	}

	badBody := httptest.NewRecorder()
	badRequest := httptest.NewRequest(http.MethodPost, "/rebuild", strings.NewReader(`{`))
	badRequest.Header.Set("X-Admin-Token", "secret")
	handler.ServeHTTP(badBody, badRequest)
	if badBody.Code != http.StatusBadRequest {
		t.Fatalf("bad body code=%d body=%s", badBody.Code, badBody.Body.String())
	}

	rebuild := httptest.NewRecorder()
	rebuildRequest := httptest.NewRequest(http.MethodPost, "/rebuild", strings.NewReader(`{"projection":"test-projection"}`))
	rebuildRequest.Header.Set("X-Admin-Token", "secret")
	handler.ServeHTTP(rebuild, rebuildRequest)
	if rebuild.Code != http.StatusOK || !strings.Contains(rebuild.Body.String(), `"action":"rebuild"`) {
		t.Fatalf("rebuild code=%d body=%s", rebuild.Code, rebuild.Body.String())
	}

	// Record a failure beyond the only event in the stream so the restarted
	// projector cannot clear it before the replay request is handled.
	if err := failures.Record(ctx, nil, Failure{Projection: "test-projection", Position: 2, EventID: "manual-e2", Attempts: 1}); err != nil {
		t.Fatal(err)
	}
	replay := httptest.NewRecorder()
	replayRequest := httptest.NewRequest(http.MethodPost, "/replay", strings.NewReader(`{"projection":"test-projection"}`))
	replayRequest.Header.Set("X-Admin-Token", "secret")
	handler.ServeHTTP(replay, replayRequest)
	if replay.Code != http.StatusOK || !strings.Contains(replay.Body.String(), `"action":"replay"`) {
		t.Fatalf("replay code=%d body=%s", replay.Code, replay.Body.String())
	}

	unknown := httptest.NewRecorder()
	unknownRequest := httptest.NewRequest(http.MethodPost, "/rebuild", strings.NewReader(`{"projection":"missing"}`))
	unknownRequest.Header.Set("X-Admin-Token", "secret")
	handler.ServeHTTP(unknown, unknownRequest)
	if unknown.Code != http.StatusNotFound {
		t.Fatalf("unknown projection code=%d body=%s", unknown.Code, unknown.Body.String())
	}

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("worker should stop with the failed maintenance error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not stop after failed maintenance")
	}

	var nilWorker *Worker
	if nilWorker.Handler() != nil {
		t.Fatal("nil worker handler should be nil")
	}
}
