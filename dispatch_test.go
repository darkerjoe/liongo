package liongo

import (
	"context"
	"errors"
	"github.com/darkerjoe/liongo/apientry"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

func TestAppRegisterAction(t *testing.T) {
	app := newTestAppWithOptions(t, Options{})
	defer app.Close()
	if err := app.RegisterAction("task.read", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "ok", Data: invocation.Action}, nil
	}); err != nil {
		t.Fatal(err)
	}
	reply, err := app.Dispatch(context.Background(), core.Invocation{Action: "task.read"})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "ok" || reply.Data != "task.read" {
		t.Fatalf("reply=%+v", reply)
	}
	if _, err := app.Dispatch(context.Background(), core.Invocation{Action: "missing"}); err == nil {
		t.Fatal("missing action should fail")
	}
	if err := app.RegisterAction("task.read", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{}, nil
	}); err == nil {
		t.Fatal("duplicate action should fail")
	}
}

func newTestAppWithOptions(t *testing.T, opts Options) *App {
	t.Helper()
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/ping", Method: "GET", Handler: func(apientry.Request, apientry.Response) {}})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	opts.Table = table
	app, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func TestAppCustomDispatcher(t *testing.T) {
	app := newTestAppWithOptions(t, Options{Dispatcher: stubDispatcher{}})
	defer app.Close()
	reply, err := app.Dispatch(context.Background(), core.Invocation{Action: "custom"})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "custom" {
		t.Fatalf("reply=%+v", reply)
	}
	if err := app.RegisterAction("x", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{}, nil
	}); err == nil {
		t.Fatal("custom dispatcher should reject action registration")
	}
}

func TestAppRegisterCommand(t *testing.T) {
	app := newTestAppWithOptions(t, Options{})
	called := false
	if err := app.RegisterCommand("hello", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		called = true
		if invocation.StringAttr("cli.command") != "hello" {
			t.Fatalf("attrs=%+v", invocation.Attributes)
		}
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"app", "hello", "--name=lion"}
	if err := app.CLI().Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("command was not called")
	}
}

func TestAppDispatchAuthz(t *testing.T) {
	authorizer := &fakeDispatchAuthorizer{allow: true}
	app := newTestAppWithOptions(t, Options{DispatchAuthz: &DispatchAuthz{
		Authorizer: authorizer,
		Principal: func(context.Context, core.Invocation) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1"}, nil
		},
		Action: func(core.Invocation) (string, error) { return "task.read", nil },
		Resource: func(core.Invocation) (core.Resource, error) {
			return core.Resource{Type: "task", ID: "a1"}, nil
		},
	}})
	defer app.Close()
	if err := app.RegisterAction("grpc", func(ctx context.Context, _ core.Invocation) (core.Reply, error) {
		if principal, ok := core.PrincipalFrom(ctx); !ok || principal.SubjectID != "u1" {
			t.Fatalf("principal missing: %+v", principal)
		}
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	reply, err := app.Dispatch(context.Background(), core.Invocation{Entry: "grpc", Action: "grpc", Resource: "a1"})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "ok" || authorizer.action != "task.read" {
		t.Fatalf("reply=%+v action=%q", reply, authorizer.action)
	}
	authorizer.allow = false
	if _, err := app.Dispatch(context.Background(), core.Invocation{Entry: "grpc", Action: "grpc"}); !errors.Is(err, ErrDispatchForbidden) {
		t.Fatalf("err=%v", err)
	}
}

func TestAppExternalEntry(t *testing.T) {
	core.RegisterEntry("test-external-entry", func(map[string]any) (core.Entry, error) {
		return externalEntry{}, nil
	})
	app := newTestAppWithOptions(t, Options{Entries: map[string]map[string]any{"test-external-entry": nil}})
	var called bool
	if err := app.RegisterAction("external.ping", func(context.Context, core.Invocation) (core.Reply, error) {
		called = true
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.Entry("test-external-entry").Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("external entry did not dispatch")
	}
}

type externalEntry struct{}

func (externalEntry) Name() string { return "test-external-entry" }
func (externalEntry) Run(ctx context.Context, app core.Dispatcher) error {
	_, err := app.Dispatch(ctx, core.Invocation{Entry: "test-external-entry", Action: "external.ping"})
	return err
}

type fakeDispatchAuthorizer struct {
	allow  bool
	action string
}

func (f *fakeDispatchAuthorizer) Authorize(_ context.Context, req core.AuthzRequest) (core.Decision, error) {
	f.action = req.Action
	return core.Decision{Allow: f.allow}, nil
}

func (f *fakeDispatchAuthorizer) BatchAuthorize(ctx context.Context, requests []core.AuthzRequest) ([]core.Decision, error) {
	decisions := make([]core.Decision, 0, len(requests))
	for _, request := range requests {
		decision, err := f.Authorize(ctx, request)
		if err != nil {
			return nil, err
		}
		decisions = append(decisions, decision)
	}
	return decisions, nil
}

func TestAppDispatchHTTPInvocation(t *testing.T) {
	app := newTestAppWithOptions(t, Options{})
	defer app.Close()
	request := httptest.NewRequest(http.MethodGet, "/en/app/demo/ping", nil)
	response := httptest.NewRecorder()
	if _, err := app.Dispatch(context.Background(), core.Invocation{
		Entry: "api", Action: "http",
		Attributes: map[string]any{
			"http.request":      request,
			"http.response":     response,
			"http.request_name": "api",
		},
	}); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusNoContent {
		t.Fatalf("status=%d", response.Code)
	}
}

type stubDispatcher struct{}

func (stubDispatcher) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{Code: "custom"}, nil
}
