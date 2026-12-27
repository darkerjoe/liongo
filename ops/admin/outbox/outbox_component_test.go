// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Outbox validation, parameter parsing and health tests
// +----------------------------------------------------------------------
package outbox

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/ops/admin"
)

func TestOutboxNewValidation(t *testing.T) {
	if _, err := New(Options{}); err == nil || !strings.Contains(err.Error(), "db is required") {
		t.Fatalf("missing db error=%v", err)
	}
	if _, err := New(Options{
		Replay: func(context.Context, int64, int) (int, error) { return 0, nil },
	}); err == nil || !strings.Contains(err.Error(), "db is required") {
		t.Fatalf("missing count dead error=%v", err)
	}
	if _, err := New(Options{
		CountDead: func(context.Context) (int64, error) { return 0, nil },
	}); err == nil || !strings.Contains(err.Error(), "db is required") {
		t.Fatalf("missing replay error=%v", err)
	}
}

func TestOutboxRegisterValidation(t *testing.T) {
	var nilComponent *Component
	if err := nilComponent.Register(admin.NewRegistry()); err == nil || !strings.Contains(err.Error(), "component or registry is nil") {
		t.Fatalf("nil component error=%v", err)
	}
	component, err := New(Options{
		Replay:    func(context.Context, int64, int) (int, error) { return 0, nil },
		CountDead: func(context.Context) (int64, error) { return 0, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := component.Register(nil); err == nil || !strings.Contains(err.Error(), "component or registry is nil") {
		t.Fatalf("nil registry error=%v", err)
	}
}

func TestInt64Param(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]any
		want   int64
	}{
		{name: "missing", params: map[string]any{}, want: 9},
		{name: "float", params: map[string]any{"v": float64(7)}, want: 7},
		{name: "int", params: map[string]any{"v": int(6)}, want: 6},
		{name: "int64", params: map[string]any{"v": int64(5)}, want: 5},
		{name: "string", params: map[string]any{"v": " 42 "}, want: 42},
		{name: "bad string", params: map[string]any{"v": "nope"}, want: 9},
		{name: "unsupported", params: map[string]any{"v": true}, want: 9},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := int64Param(tc.params, "v", 9); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestOutboxHealthStatusAndInvalidLimit(t *testing.T) {
	countErr := errors.New("dead table missing")
	component, err := New(Options{
		Name:      "events",
		Replay:    func(context.Context, int64, int) (int, error) { return 1, nil },
		CountDead: func(context.Context) (int64, error) { return 0, countErr },
	})
	if err != nil {
		t.Fatal(err)
	}
	registry := admin.NewRegistry()
	if err := component.Register(registry); err != nil {
		t.Fatal(err)
	}
	handler := registry.Handler(admin.HandlerOptions{})

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if health.Code != http.StatusOK || !strings.Contains(health.Body.String(), `"status":"unhealthy"`) || !strings.Contains(health.Body.String(), "dead table missing") {
		t.Fatalf("health body=%s", health.Body.String())
	}

	status := httptest.NewRecorder()
	handler.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/admin/v1/status", nil))
	if status.Code != http.StatusInternalServerError {
		t.Fatalf("status code=%d body=%s", status.Code, status.Body.String())
	}

	// A bad limit is rejected by the action before replay is invoked.
	action := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/outbox/events/actions/replay_dead", strings.NewReader(`{"limit":0}`))
	handler.ServeHTTP(action, request)
	if action.Code != http.StatusAccepted {
		t.Fatalf("action code=%d body=%s", action.Code, action.Body.String())
	}

	countErr = nil
	healthy := httptest.NewRecorder()
	handler.ServeHTTP(healthy, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if healthy.Code != http.StatusOK || !strings.Contains(healthy.Body.String(), `"status":"healthy"`) {
		t.Fatalf("healthy body=%s", healthy.Body.String())
	}
	okStatus := httptest.NewRecorder()
	handler.ServeHTTP(okStatus, httptest.NewRequest(http.MethodGet, "/admin/v1/status", nil))
	if okStatus.Code != http.StatusOK || !strings.Contains(okStatus.Body.String(), `"dead_events":0`) {
		t.Fatalf("ok status body=%s", okStatus.Body.String())
	}
}
