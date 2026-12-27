// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Admin server lifecycle, audit failure and helper tests
// +----------------------------------------------------------------------
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAdminServerLifecycle(t *testing.T) {
	server := NewServer("127.0.0.1:0", http.NotFoundHandler())
	if server.ShutdownTimeout != 5*time.Second {
		t.Fatalf("shutdown timeout=%v", server.ShutdownTimeout)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := server.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled run error=%v", err)
	}
	if err := (&Server{}).Run(context.Background()); err == nil || !strings.Contains(err.Error(), "handler is nil") {
		t.Fatalf("nil handler error=%v", err)
	}
	if err := NewServer("bad addr", http.NotFoundHandler()).Run(context.Background()); err == nil {
		t.Fatal("invalid address should fail")
	}
}

func TestAdminAuditorFuncAndHelpers(t *testing.T) {
	called := false
	auditor := AuditorFunc(func(context.Context, AuditEvent) error {
		called = true
		return nil
	})
	if err := auditor.Record(context.Background(), AuditEvent{}); err != nil || !called {
		t.Fatalf("auditor called=%v err=%v", called, err)
	}
	if got := joinErrors("", "new"); got != "new" {
		t.Fatalf("empty join=%q", got)
	}
	if got := joinErrors("existing", "new"); got != "existing; new" {
		t.Fatalf("existing join=%q", got)
	}
	registry := newTestRegistry(t)
	component, ok := registry.component("projection", "task-view")
	if !ok || component.Kind != "projection" {
		t.Fatalf("component=%+v ok=%v", component, ok)
	}
	if _, ok := registry.component("projection", "missing"); ok {
		t.Fatal("missing component should not be found")
	}
	if err := validateName("name", " "); err == nil {
		t.Fatal("blank name should be invalid")
	}
}

func TestAdminActionAuditFailure(t *testing.T) {
	registry := newTestRegistry(t)
	handler := registry.Handler(HandlerOptions{
		Auditor: AuditorFunc(func(context.Context, AuditEvent) error {
			return errors.New("audit unavailable")
		}),
	})
	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/projection/task-view/actions/rebuild", strings.NewReader(`{}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusInternalServerError || !strings.Contains(recorder.Body.String(), "audit unavailable") {
		t.Fatalf("code=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestAdminActionPanicIsRecorded(t *testing.T) {
	registry := NewRegistry()
	if err := registry.RegisterComponent(Component{Kind: "projection", Name: "panic"}); err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterAction(Action{
		ComponentKind: "projection", ComponentName: "panic", Name: "boom",
		Run: func(context.Context, ActionRequest) (any, error) { panic("boom") },
	}); err != nil {
		t.Fatal(err)
	}
	handler := registry.Handler(HandlerOptions{})
	request := httptest.NewRequest(http.MethodPost, "/admin/v1/components/projection/panic/actions/boom", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("code=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var operation Operation
	if err := json.Unmarshal(recorder.Body.Bytes(), &operation); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for operation.State != OperationFailed {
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
	if !strings.Contains(operation.Error, "action panic") {
		t.Fatalf("operation error=%q", operation.Error)
	}
}
