// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projection adapter for generic ops/admin tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ops/admin"
)

func TestWorkerRegisterAdminAction(t *testing.T) {
	store := newProjectionStore(t, projectionEnvelope("admin-e1"))
	projector, err := NewProjector(Options{
		Store: store, Projection: newTestProjection(), Checkpoints: NewMemoryCheckpoints(),
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := NewWorkerWithOptions([]*Projector{projector}, WorkerOptions{DisableHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- worker.Run(ctx) }()
	for i := 0; i < 1000; i++ {
		worker.mu.Lock()
		running := worker.running
		worker.mu.Unlock()
		if running {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	registry := admin.NewRegistry()
	if err := worker.RegisterAdmin(registry); err != nil {
		cancel()
		t.Fatal(err)
	}
	handler := registry.Handler(admin.HandlerOptions{})
	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/projection/test-projection/actions/rebuild", strings.NewReader(`{}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		cancel()
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var operation admin.Operation
	if err := json.Unmarshal(recorder.Body.Bytes(), &operation); err != nil {
		cancel()
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for operation.State != admin.OperationSucceeded {
		if operation.State == admin.OperationFailed || operation.State == admin.OperationAuditFailed || time.Now().After(deadline) {
			cancel()
			t.Fatalf("operation=%+v", operation)
		}
		time.Sleep(5 * time.Millisecond)
		recorder = httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/v1/operations/"+operation.ID, nil))
		if err := json.Unmarshal(recorder.Body.Bytes(), &operation); err != nil {
			cancel()
			t.Fatal(err)
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not stop")
	}
}
