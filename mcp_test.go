// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Tool 注册与 Route 映射测试
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	coremcp "github.com/darkerjoe/liongo/v8/mcp"
)

func TestMCPRegisterTool(t *testing.T) {
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("task.read", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		return core.Reply{Data: invocation.Payload}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterTool(coremcp.Tool{
		Name:        "task.read",
		Description: "read a task",
		Action:      "task.read",
		InputSchema: []byte(`{"type":"object"}`),
		ReadOnly:    true,
	}); err != nil {
		t.Fatal(err)
	}
	if tools := app.MCPTools(); len(tools) != 1 || tools[0].Name != "task.read" {
		t.Fatalf("tools=%+v", tools)
	}
	reply, err := app.DispatchRoute(context.Background(), core.RouteRequest{
		Entry: "mcp", Protocol: "mcp", Operation: "task.read", Target: "task.read",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "" {
		t.Fatalf("reply=%+v", reply)
	}
	if err := app.RegisterTool(coremcp.Tool{
		Name: "task.read", Action: "task.read", InputSchema: []byte(`{"type":"object"}`),
	}); err == nil {
		t.Fatal("duplicate tool should fail")
	}
}

func TestMCPToolNotExposedAsHTTP(t *testing.T) {
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Data: "pong"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterTool(coremcp.Tool{Name: "ping", Action: "ping", InputSchema: []byte(`{"type":"object"}`)}); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status=%d", recorder.Code)
	}
}

func TestMCPToolRegistrationNotifies(t *testing.T) {
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	var methods []string
	app.SetMCPNotifier(func(method string, _ any) { methods = append(methods, method) })
	if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterTool(coremcp.Tool{Name: "ping", Action: "ping", InputSchema: []byte(`{"type":"object"}`)}); err != nil {
		t.Fatal(err)
	}
	if len(methods) != 1 || methods[0] != "notifications/tools/list_changed" {
		t.Fatalf("methods=%v", methods)
	}
}
