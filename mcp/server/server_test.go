// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP JSON-RPC Server 测试
// +----------------------------------------------------------------------
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	coremcp "github.com/darkerjoe/liongo/v8/mcp"
)

type fakeProvider struct{ tools []coremcp.Tool }

func (p fakeProvider) MCPTools() []coremcp.Tool         { return p.tools }
func (p fakeProvider) MCPResources() []coremcp.Resource { return nil }
func (p fakeProvider) MCPPrompts() []coremcp.Prompt     { return nil }

type fakeApp struct {
	reply  core.Reply
	err    error
	called core.Invocation
}

func (f *fakeApp) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return f.reply, f.err
}
func (f *fakeApp) DispatchRoute(_ context.Context, request core.RouteRequest) (core.Reply, error) {
	f.called = core.Invocation{Action: request.Operation, Payload: request.Payload}
	return f.reply, f.err
}

func testServer(t *testing.T) (*Server, *fakeApp) {
	t.Helper()
	app := &fakeApp{reply: core.Reply{Data: map[string]any{"ok": true}}}
	provider := fakeProvider{tools: []coremcp.Tool{{
		Name: "task.read", Description: "read", Action: "task.read",
		InputSchema: []byte(`{"type":"object","required":["id"],"properties":{"id":{"type":"string"}}}`),
	}}}
	return NewServer(app, provider, "test", "1.0.0"), app
}

func TestServerInitializeAndList(t *testing.T) {
	server, _ := testServer(t)
	response := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	if response == nil || response.Error != nil {
		t.Fatalf("response=%+v", response)
	}
	response = server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	if response == nil || response.Error != nil {
		t.Fatalf("response=%+v", response)
	}
}

func TestServerToolCall(t *testing.T) {
	server, app := testServer(t)
	raw := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task.read","arguments":{"id":"1"}}}`)
	response := server.Handle(context.Background(), raw)
	if response == nil || response.Error != nil {
		t.Fatalf("response=%+v message=%s", response, response.Error.Message)
	}
	if app.called.Action != "task.read" || app.called.Payload == nil {
		t.Fatalf("called=%+v", app.called)
	}
}

func TestServerRejectsInvalidArguments(t *testing.T) {
	server, _ := testServer(t)
	raw := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task.read","arguments":{}}}`)
	response := server.Handle(context.Background(), raw)
	if response == nil || response.Error == nil || response.Error.Code != codeInvalidParams {
		t.Fatalf("response=%+v", response)
	}
}

func TestServerNotificationIsSilent(t *testing.T) {
	server, _ := testServer(t)
	raw := []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if response := server.Handle(context.Background(), raw); response != nil {
		t.Fatalf("notification response=%+v", response)
	}
}

func TestServerInvalidJSON(t *testing.T) {
	server, _ := testServer(t)
	response := server.Handle(context.Background(), []byte(`{`))
	var encoded map[string]any
	if response == nil {
		t.Fatal("expected error")
	}
	data, _ := json.Marshal(response)
	_ = json.Unmarshal(data, &encoded)
}

func TestServerToolErrorIsResult(t *testing.T) {
	server, app := testServer(t)
	app.err = errors.New("tool failed")
	raw := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task.read","arguments":{"id":"1"}}}`)
	response := server.Handle(context.Background(), raw)
	if response == nil || response.Error != nil {
		t.Fatalf("response=%+v", response)
	}
	result, ok := response.Result.(map[string]any)
	if !ok || result["isError"] != true {
		t.Fatalf("result=%+v", response.Result)
	}
}

func TestServerInitializeVersion(t *testing.T) {
	server, _ := testServer(t)
	response := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`))
	result := response.Result.(map[string]any)
	if result["protocolVersion"] != protocolVersion {
		t.Fatalf("result=%+v", result)
	}
}

func TestServerToolPagination(t *testing.T) {
	tools := make([]coremcp.Tool, 0, 60)
	for i := 0; i < 60; i++ {
		tools = append(tools, coremcp.Tool{Name: "tool.", Action: "action"})
	}
	app := &fakeApp{}
	server := NewServer(app, fakeProvider{tools: tools}, "test", "1.0.0")
	first := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	firstResult := first.Result.(map[string]any)
	if len(firstResult["tools"].([]map[string]any)) != 50 || firstResult["nextCursor"] != "50" {
		t.Fatalf("first=%+v", firstResult)
	}
	second := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{"cursor":"50"}}`))
	secondResult := second.Result.(map[string]any)
	if len(secondResult["tools"].([]map[string]any)) != 10 || secondResult["nextCursor"] != nil {
		t.Fatalf("second=%+v", secondResult)
	}
}

func TestServerPublish(t *testing.T) {
	server, _ := testServer(t)
	ch, unsubscribe := server.Subscribe()
	defer unsubscribe()
	server.Publish("notifications/tools/list_changed", nil)
	select {
	case message := <-ch:
		if !strings.Contains(string(message), "notifications/tools/list_changed") {
			t.Fatalf("message=%s", message)
		}
	default:
		t.Fatal("notification not delivered")
	}
}

type slowApp struct{}

func (slowApp) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, nil
}
func (slowApp) DispatchRoute(ctx context.Context, _ core.RouteRequest) (core.Reply, error) {
	<-ctx.Done()
	return core.Reply{}, ctx.Err()
}

func TestServerToolTimeout(t *testing.T) {
	provider := fakeProvider{tools: []coremcp.Tool{{
		Name: "slow", Action: "slow", InputSchema: []byte(`{"type":"object"}`),
	}}}
	server := NewServer(slowApp{}, provider, "test", "1.0.0")
	server.SetToolTimeout(10 * time.Millisecond)
	raw := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"slow","arguments":{}}}`)
	response := server.Handle(context.Background(), raw)
	if response == nil || response.Error != nil {
		t.Fatalf("response=%+v", response)
	}
	result, ok := response.Result.(map[string]any)
	if !ok || result["isError"] != true {
		t.Fatalf("result=%+v", response.Result)
	}
}

type noopApp struct{}

func (noopApp) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, nil
}
func (noopApp) DispatchRoute(context.Context, core.RouteRequest) (core.Reply, error) {
	return core.Reply{Data: map[string]any{"ok": true}}, nil
}

func TestServerConcurrentToolCalls(t *testing.T) {
	provider := fakeProvider{tools: []coremcp.Tool{{
		Name: "ping", Action: "ping", InputSchema: []byte(`{"type":"object"}`),
	}}}
	server := NewServer(noopApp{}, provider, "test", "1.0.0")
	const workers = 50
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		go func() {
			raw := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ping","arguments":{}}}`)
			response := server.Handle(context.Background(), raw)
			if response == nil || response.Error != nil {
				errs <- fmt.Errorf("response=%+v", response)
				return
			}
			errs <- nil
		}()
	}
	for i := 0; i < workers; i++ {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}
