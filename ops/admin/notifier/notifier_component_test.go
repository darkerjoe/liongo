// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Notifier component health and status tests
// +----------------------------------------------------------------------
package notifier

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/ops/admin"
)

func TestRegisterNotifierValidation(t *testing.T) {
	if err := Register(nil, Options{Stats: func() Snapshot { return Snapshot{} }}); err == nil || !strings.Contains(err.Error(), "registry is nil") {
		t.Fatalf("nil registry error=%v", err)
	}
	if err := Register(admin.NewRegistry(), Options{}); err == nil || !strings.Contains(err.Error(), "stats function is required") {
		t.Fatalf("nil stats error=%v", err)
	}
}

func TestRegisterNotifierHealthAndStatus(t *testing.T) {
	snapshot := Snapshot{Enqueued: 3, Sent: 1, Pending: 2}
	registry := admin.NewRegistry()
	if err := Register(registry, Options{
		Channel: "mail",
		Stats:   func() Snapshot { return snapshot },
	}); err != nil {
		t.Fatal(err)
	}
	handler := registry.Handler(admin.HandlerOptions{})

	capabilities := httptest.NewRecorder()
	handler.ServeHTTP(capabilities, httptest.NewRequest(http.MethodGet, "/admin/v1/capabilities", nil))
	if capabilities.Code != http.StatusOK {
		t.Fatalf("capabilities status=%d body=%s", capabilities.Code, capabilities.Body.String())
	}
	if !strings.Contains(capabilities.Body.String(), `"name":"default"`) {
		t.Fatalf("default component name missing: %s", capabilities.Body.String())
	}

	status := httptest.NewRecorder()
	handler.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/admin/v1/status", nil))
	if status.Code != http.StatusOK {
		t.Fatalf("status code=%d body=%s", status.Code, status.Body.String())
	}
	var statusBody map[string]any
	if err := json.Unmarshal(status.Body.Bytes(), &statusBody); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status.Body.String(), `"channel":"mail"`) || !strings.Contains(status.Body.String(), `"pending":2`) {
		t.Fatalf("status body=%s", status.Body.String())
	}

	healthy := httptest.NewRecorder()
	handler.ServeHTTP(healthy, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if healthy.Code != http.StatusOK || !strings.Contains(healthy.Body.String(), `"status":"healthy"`) {
		t.Fatalf("healthy body=%s", healthy.Body.String())
	}

	snapshot.Closed = true
	unhealthy := httptest.NewRecorder()
	handler.ServeHTTP(unhealthy, httptest.NewRequest(http.MethodGet, "/admin/v1/health", nil))
	if unhealthy.Code != http.StatusOK {
		t.Fatalf("unhealthy code=%d", unhealthy.Code)
	}
	body := unhealthy.Body.String()
	if !strings.Contains(body, `"status":"unhealthy"`) || !strings.Contains(body, "queue is closed") {
		t.Fatalf("unhealthy body=%s", body)
	}
}
