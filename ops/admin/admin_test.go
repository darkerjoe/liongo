// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Generic ops/admin handler tests
// +----------------------------------------------------------------------
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func newTestRegistry(t *testing.T) *Registry {
	t.Helper()
	registry := NewRegistry()
	if err := registry.RegisterComponent(Component{
		Kind: "projection", Name: "task-view", Description: "task read model",
		Health: func(context.Context) Health { return Health{Status: HealthHealthy} },
		Status: func(context.Context) (any, error) {
			return map[string]any{"checkpoint": 10, "lag": 0}, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterAction(Action{
		ComponentKind: "projection", ComponentName: "task-view", Name: "rebuild",
		Run: func(_ context.Context, request ActionRequest) (any, error) {
			return map[string]any{"rebuilt": true, "params": request.Params}, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	return registry
}

type recordingAuditor struct {
	mu     sync.Mutex
	events []AuditEvent
}

func (a *recordingAuditor) Record(_ context.Context, event AuditEvent) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, event)
	return nil
}

func TestAdminHandlerAsyncOperation(t *testing.T) {
	registry := newTestRegistry(t)
	auditor := &recordingAuditor{}
	handler := registry.Handler(HandlerOptions{
		Authorizer: AuthorizerFunc(func(context.Context, *http.Request) (Identity, error) {
			return Identity{SubjectID: "user-1", SubjectType: "user", TenantID: "tenant-1"}, nil
		}),
		Auditor: auditor,
	})
	body := `{"projection":"task-view","params":{"force":true}}`
	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/projection/task-view/actions/rebuild", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var operation Operation
	if err := json.Unmarshal(recorder.Body.Bytes(), &operation); err != nil {
		t.Fatal(err)
	}
	if operation.ID == "" {
		t.Fatal("missing operation id")
	}
	deadline := time.Now().Add(time.Second)
	for {
		recorder = httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/v1/operations/"+operation.ID, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("operation status=%d body=%s", recorder.Code, recorder.Body.String())
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &operation); err != nil {
			t.Fatal(err)
		}
		if operation.State == OperationSucceeded {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("operation did not finish: %+v", operation)
		}
		time.Sleep(5 * time.Millisecond)
	}
	if operation.Component != "projection" || operation.Name != "task-view" || operation.Action != "rebuild" {
		t.Fatalf("operation=%+v", operation)
	}
	auditor.mu.Lock()
	defer auditor.mu.Unlock()
	if len(auditor.events) < 2 {
		t.Fatalf("audit events=%+v", auditor.events)
	}
}

func TestAdminHandlerCapabilitiesAndStatus(t *testing.T) {
	registry := newTestRegistry(t)
	handler := registry.Handler(HandlerOptions{})
	for _, path := range []string{"/admin/v1/capabilities", "/admin/v1/health", "/admin/v1/status"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("path=%s status=%d body=%s", path, recorder.Code, recorder.Body.String())
		}
	}
}

func TestAdminHandlerAuthErrors(t *testing.T) {
	registry := newTestRegistry(t)
	handler := registry.Handler(HandlerOptions{Authorizer: AuthorizerFunc(func(context.Context, *http.Request) (Identity, error) {
		return Identity{}, ErrUnauthorized
	})})
	for _, path := range []string{"/admin/v1/status", "/admin/v1/operations/x"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("path=%s status=%d", path, recorder.Code)
		}
	}
	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/projection/task-view/actions/missing", strings.NewReader(`{}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized action status=%d", recorder.Code)
	}
}

func TestRegistryValidation(t *testing.T) {
	registry := NewRegistry()
	if err := registry.RegisterAction(Action{ComponentKind: "missing", ComponentName: "x", Name: "run", Run: func(context.Context, ActionRequest) (any, error) {
		return nil, nil
	}}); !errors.Is(err, ErrUnknownComponent) {
		t.Fatalf("err=%v", err)
	}
	if err := registry.RegisterComponent(Component{Kind: "projection", Name: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterComponent(Component{Kind: "projection", Name: "x"}); err == nil {
		t.Fatal("duplicate component must fail")
	}
}
