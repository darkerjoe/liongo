// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Retention component validation, run and HTTP action tests
// +----------------------------------------------------------------------
package retention

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ops/admin"
)

type failingPruner struct {
	count int64
	err   error
}

func (p *failingPruner) PruneAudit(context.Context, time.Time, int) (int64, error) {
	return p.count, p.err
}

func TestRetentionNewValidation(t *testing.T) {
	if _, err := New(Options{Interval: time.Minute}); err == nil || !strings.Contains(err.Error(), "pruner is required") {
		t.Fatalf("nil pruner error=%v", err)
	}
	if _, err := New(Options{Pruner: fakePruner{}, Interval: 0}); err == nil || !strings.Contains(err.Error(), "interval must be positive") {
		t.Fatalf("interval error=%v", err)
	}
	if _, err := New(Options{Pruner: fakePruner{}, Interval: time.Minute, RetainFor: -time.Second}); err == nil || !strings.Contains(err.Error(), "retain duration cannot be negative") {
		t.Fatalf("retain error=%v", err)
	}
}

func TestRetentionRunAndNilReceiver(t *testing.T) {
	var nilComponent *Component
	if err := nilComponent.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "component is nil") {
		t.Fatalf("nil component Run error=%v", err)
	}
	component, err := New(Options{Pruner: &failingPruner{count: 2}, Interval: time.Hour, RetainFor: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := component.Run(ctx); err != nil {
		t.Fatalf("Run on cancelled context=%v", err)
	}
	if component.lastPrune != 2 {
		t.Fatalf("lastPrune=%d, want 2", component.lastPrune)
	}
}

func TestRetentionRegisterValidationAndHTTP(t *testing.T) {
	component, err := New(Options{Pruner: &failingPruner{count: 4}, Interval: time.Minute, RetainFor: time.Hour, Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	var nilComponent *Component
	if err := nilComponent.Register(admin.NewRegistry()); err == nil || !strings.Contains(err.Error(), "component or registry is nil") {
		t.Fatalf("nil component register error=%v", err)
	}
	if err := component.Register(nil); err == nil || !strings.Contains(err.Error(), "component or registry is nil") {
		t.Fatalf("nil registry register error=%v", err)
	}
	registry := admin.NewRegistry()
	if err := component.Register(registry); err != nil {
		t.Fatal(err)
	}
	handler := registry.Handler(admin.HandlerOptions{})

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if health.Code != http.StatusOK || !strings.Contains(health.Body.String(), `"status":"healthy"`) {
		t.Fatalf("health body=%s", health.Body.String())
	}

	status := httptest.NewRecorder()
	handler.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/admin/v1/status", nil))
	if status.Code != http.StatusOK {
		t.Fatalf("status code=%d body=%s", status.Code, status.Body.String())
	}
	if !strings.Contains(status.Body.String(), `"limit":5`) || !strings.Contains(status.Body.String(), `"interval":"1m0s"`) {
		t.Fatalf("status body=%s", status.Body.String())
	}

	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/retention/authz/actions/prune", strings.NewReader(`{}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("action code=%d body=%s", response.Code, response.Body.String())
	}
	var operation admin.Operation
	if err := json.Unmarshal(response.Body.Bytes(), &operation); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for operation.State != admin.OperationSucceeded {
		if time.Now().After(deadline) {
			t.Fatalf("operation=%+v", operation)
		}
		time.Sleep(5 * time.Millisecond)
		poll := httptest.NewRecorder()
		handler.ServeHTTP(poll, httptest.NewRequest(http.MethodGet, "/admin/v1/operations/"+operation.ID, nil))
		if err := json.Unmarshal(poll.Body.Bytes(), &operation); err != nil {
			t.Fatal(err)
		}
	}
	if component.lastPrune != 4 {
		t.Fatalf("lastPrune=%d, want 4", component.lastPrune)
	}

	// A failing prune must surface through health and status.
	component.policy.Pruner = &failingPruner{err: errors.New("prune failed")}
	if _, err := component.policy.Prune(context.Background()); !errors.Is(err, component.policy.Pruner.(*failingPruner).err) {
		t.Fatalf("prune error=%v", err)
	}
	unhealthy := httptest.NewRecorder()
	handler.ServeHTTP(unhealthy, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if unhealthy.Code != http.StatusOK {
		t.Fatalf("unhealthy code=%d", unhealthy.Code)
	}
	if !strings.Contains(unhealthy.Body.String(), "prune failed") {
		t.Fatalf("health body=%s", unhealthy.Body.String())
	}
}
