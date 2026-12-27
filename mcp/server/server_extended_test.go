// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP resources, prompts and request validation tests
// +----------------------------------------------------------------------
package server

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/core"
	coremcp "github.com/darkerjoe/liongo/mcp"
)

type extendedProvider struct {
	tools     []coremcp.Tool
	resources []coremcp.Resource
	prompts   []coremcp.Prompt
}

func (p extendedProvider) MCPTools() []coremcp.Tool         { return p.tools }
func (p extendedProvider) MCPResources() []coremcp.Resource { return p.resources }
func (p extendedProvider) MCPPrompts() []coremcp.Prompt     { return p.prompts }

type dispatchOnly struct{}

func (dispatchOnly) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, nil
}

func newExtendedServer(app core.Dispatcher) *Server {
	provider := extendedProvider{
		tools: []coremcp.Tool{{
			Name: "task.read", Description: "read",
			InputSchema: []byte(`{"type":"object","required":["id"],"properties":{"id":{"type":"string"}}}`),
		}},
		resources: []coremcp.Resource{{URI: "task://1", Name: "task 1", MimeType: "application/json"}},
		prompts: []coremcp.Prompt{{
			Name: "greet", Description: "greeting", Template: "Hello {{name}}",
			Arguments: []coremcp.PromptArgument{{Name: "name", Description: "name", Required: true}},
		}},
	}
	return NewServer(app, provider, "test", "1.0.0")
}

func TestServerRequestDispatchEdges(t *testing.T) {
	server := newExtendedServer(&fakeApp{})
	if response := server.Handle(context.Background(), []byte(`{"jsonrpc":"1.0","id":1,"method":"ping"}`)); response == nil || response.Error == nil {
		t.Fatalf("invalid version response=%+v", response)
	}
	if response := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1}`)); response == nil || response.Error == nil {
		t.Fatalf("missing method response=%+v", response)
	}
	if response := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)); response == nil || response.Error != nil {
		t.Fatalf("ping response=%+v", response)
	}
	if response := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"unknown"}`)); response == nil || response.Error == nil || response.Error.Code != codeMethodNotFound {
		t.Fatalf("unknown method response=%+v", response)
	}
	if response := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"cursor":"bad"}}`)); response == nil || response.Error == nil || response.Error.Code != codeInvalidParams {
		t.Fatalf("invalid cursor response=%+v", response)
	}
	if response := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{"cursor":"999"}}`)); response == nil || response.Error != nil {
		t.Fatalf("past-end cursor response=%+v", response)
	}
}

func TestServerListResourcesAndPrompts(t *testing.T) {
	server := newExtendedServer(&fakeApp{})
	resources := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/list"}`))
	if resources == nil || resources.Error != nil {
		t.Fatalf("resources response=%+v", resources)
	}
	resourceResult := resources.Result.(map[string]any)
	if len(resourceResult["resources"].([]map[string]any)) != 1 {
		t.Fatalf("resources=%+v", resourceResult)
	}
	prompts := server.Handle(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"prompts/list"}`))
	if prompts == nil || prompts.Error != nil {
		t.Fatalf("prompts response=%+v", prompts)
	}
	promptResult := prompts.Result.(map[string]any)
	if len(promptResult["prompts"].([]map[string]any)) != 1 {
		t.Fatalf("prompts=%+v", promptResult)
	}
}

func TestServerReadResourceEdges(t *testing.T) {
	ctx := context.Background()
	server := newExtendedServer(&fakeApp{reply: core.Reply{Data: map[string]any{"id": "1"}}})
	if response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{}}`)); response == nil || response.Error == nil {
		t.Fatalf("missing uri response=%+v", response)
	}
	if response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"missing"}}`)); response == nil || response.Error == nil {
		t.Fatalf("missing resource response=%+v", response)
	}
	ok := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"task://1"}}`))
	if ok == nil || ok.Error != nil {
		t.Fatalf("read response=%+v", ok)
	}
	result := ok.Result.(map[string]any)
	if len(result["contents"].([]any)) != 1 {
		t.Fatalf("contents=%+v", result)
	}

	notRoute := newExtendedServer(dispatchOnly{})
	if response := notRoute.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"task://1"}}`)); response == nil || response.Error == nil {
		t.Fatalf("non-route response=%+v", response)
	}
	failing := newExtendedServer(&fakeApp{err: errors.New("dispatch failed")})
	if response := failing.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"task://1"}}`)); response == nil || response.Error == nil {
		t.Fatalf("dispatch error response=%+v", response)
	}
}

func TestServerGetPromptEdges(t *testing.T) {
	ctx := context.Background()
	server := newExtendedServer(&fakeApp{})
	if response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":{}}`)); response == nil || response.Error == nil {
		t.Fatalf("missing prompt response=%+v", response)
	}
	if response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":{"name":"missing"}}`)); response == nil || response.Error == nil {
		t.Fatalf("unknown prompt response=%+v", response)
	}
	response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":{"name":"greet","arguments":{"name":"Joe"}}}`))
	if response == nil || response.Error != nil {
		t.Fatalf("prompt response=%+v", response)
	}
	result := response.Result.(map[string]any)
	messages := result["messages"].([]any)
	content := messages[0].(map[string]any)["content"].(map[string]any)
	if content["text"] != "Hello Joe" {
		t.Fatalf("prompt text=%v", content["text"])
	}
}

func TestServerToolCallEdges(t *testing.T) {
	ctx := context.Background()
	server := newExtendedServer(&fakeApp{})
	if response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}}`)); response == nil || response.Error == nil {
		t.Fatalf("missing tool name response=%+v", response)
	}
	if response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"missing"}}`)); response == nil || response.Error == nil {
		t.Fatalf("unknown tool response=%+v", response)
	}
	if response := server.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task.read","arguments":{"id":"1"}}}`)); response == nil || response.Error != nil {
		t.Fatalf("tool response=%+v", response)
	}

	notRoute := newExtendedServer(dispatchOnly{})
	if response := notRoute.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task.read","arguments":{"id":"1"}}}`)); response == nil || response.Error == nil {
		t.Fatalf("non-route tool response=%+v", response)
	}
	replyError := newExtendedServer(&fakeApp{reply: core.Reply{Error: errors.New("reply failed")}})
	response := replyError.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task.read","arguments":{"id":"1"}}}`))
	if response == nil || response.Error != nil {
		t.Fatalf("reply error response=%+v", response)
	}
	result := response.Result.(map[string]any)
	if result["isError"] != true {
		t.Fatalf("reply error result=%+v", result)
	}

	badSchema := extendedProvider{tools: []coremcp.Tool{{Name: "bad", InputSchema: []byte(`{`)}}}
	badServer := NewServer(&fakeApp{}, badSchema, "test", "1.0.0")
	if response := badServer.Handle(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"bad","arguments":{}}}`)); response == nil || response.Error == nil {
		t.Fatalf("bad schema response=%+v", response)
	}
}
