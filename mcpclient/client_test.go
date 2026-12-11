// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Client 单元测试
// +----------------------------------------------------------------------
package mcpclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPClientInitializeAndCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		w.Header().Set("Content-Type", "application/json")
		switch request.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", "session-1")
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-06-18","capabilities":{},"serverInfo":{"name":"test"}}}`))
		case "tools/list":
			if r.Header.Get("Mcp-Session-Id") != "session-1" {
				t.Errorf("session header=%q", r.Header.Get("Mcp-Session-Id"))
			}
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"ping","description":"ping","inputSchema":{"type":"object"}}]}}`))
		case "tools/call":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"pong"}],"isError":false}}`))
		default:
			http.Error(w, "unknown", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	client := New(NewHTTP(server.URL + "/mcp"))
	defer client.Close()
	info, err := client.Initialize(context.Background())
	if err != nil || info.ProtocolVersion != "2025-06-18" {
		t.Fatalf("info=%+v err=%v", info, err)
	}
	tools, err := client.ListTools(context.Background())
	if err != nil || len(tools) != 1 || tools[0].Name != "ping" {
		t.Fatalf("tools=%+v err=%v", tools, err)
	}
	result, err := client.CallTool(context.Background(), "ping", nil)
	if err != nil || result.IsError || len(result.Content) != 1 || result.Content[0].Text != "pong" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

type fakeTransport struct {
	responses map[string]string
}

func (f fakeTransport) RoundTrip(_ context.Context, payload []byte) ([]byte, error) {
	var request struct {
		Method string `json:"method"`
		Params struct {
			Cursor string `json:"cursor"`
		} `json:"params"`
	}
	_ = json.Unmarshal(payload, &request)
	key := request.Method
	if request.Params.Cursor != "" {
		key += ":" + request.Params.Cursor
	}
	return []byte(f.responses[key]), nil
}
func (fakeTransport) Close() error { return nil }

func TestClientPagination(t *testing.T) {
	transport := fakeTransport{responses: map[string]string{
		"tools/list":   `{"jsonrpc":"2.0","id":1,"result":{"tools":[{"name":"a"}],"nextCursor":"1"}}`,
		"tools/list:1": `{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"b"}]}}`,
	}}
	client := New(transport)
	tools, err := client.ListTools(context.Background())
	if err != nil || len(tools) != 2 || tools[1].Name != "b" {
		t.Fatalf("tools=%+v err=%v", tools, err)
	}
}

func TestClientRPCError(t *testing.T) {
	transport := fakeTransport{responses: map[string]string{
		"tools/list": `{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"nope"}}`,
	}}
	client := New(transport)
	_, err := client.ListTools(context.Background())
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("err=%v", err)
	}
}
