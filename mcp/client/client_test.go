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
package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestClientResourcesAndPrompts(t *testing.T) {
	transport := fakeTransport{responses: map[string]string{
		"resources/list": `{"jsonrpc":"2.0","id":1,"result":{"resources":[{"uri":"task://1","name":"task","mimeType":"application/json"}]}}`,
		"resources/read": `{"jsonrpc":"2.0","id":2,"result":{"contents":[{"uri":"task://1","mimeType":"application/json","text":"{\"id\":\"1\"}"}]}}`,
		"prompts/list":   `{"jsonrpc":"2.0","id":3,"result":{"prompts":[{"name":"summarize","description":"summarize"}]}}`,
		"prompts/get":    `{"jsonrpc":"2.0","id":4,"result":{"messages":[{"role":"user","content":{"type":"text","text":"hello"}}]}}`,
	}}
	client := New(transport)
	resources, err := client.ListResources(context.Background())
	if err != nil || len(resources) != 1 || resources[0].URI != "task://1" {
		t.Fatalf("resources=%+v err=%v", resources, err)
	}
	contents, err := client.ReadResource(context.Background(), "task://1")
	if err != nil || len(contents) != 1 || contents[0].Text == "" {
		t.Fatalf("contents=%+v err=%v", contents, err)
	}
	prompts, err := client.ListPrompts(context.Background())
	if err != nil || len(prompts) != 1 || prompts[0].Name != "summarize" {
		t.Fatalf("prompts=%+v err=%v", prompts, err)
	}
	messages, err := client.GetPrompt(context.Background(), "summarize", map[string]string{"text": "hello"})
	if err != nil || len(messages) != 1 || messages[0].Content.Text != "hello" {
		t.Fatalf("messages=%+v err=%v", messages, err)
	}
}

func TestHTTPTransportRetriesSafeCallsOnly(t *testing.T) {
	var attempts int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			http.Error(w, "temporary", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-06-18","capabilities":{}}}`))
	}))
	defer server.Close()
	transport := NewHTTP(server.URL + "/mcp")
	transport.RetryBackoff = time.Millisecond
	client := New(transport)
	if _, err := client.Initialize(context.Background()); err != nil {
		t.Fatal(err)
	}
	if attempts != 2 {
		t.Fatalf("safe attempts=%d", attempts)
	}
	attempts = 0
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		http.Error(w, "temporary", http.StatusInternalServerError)
	})
	if _, err := client.CallTool(context.Background(), "ping", nil); err == nil {
		t.Fatal("unsafe call should fail")
	}
	if attempts != 1 {
		t.Fatalf("unsafe attempts=%d", attempts)
	}
}

func TestHTTPClientNotifications(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if r.Header.Get("Mcp-Session-Id") != "session-1" {
				http.Error(w, "missing session", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			_, _ = w.Write([]byte("data: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/tools/list_changed\"}\n\n"))
			if flusher != nil {
				flusher.Flush()
			}
			<-r.Context().Done()
			return
		}
		var request struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		w.Header().Set("Content-Type", "application/json")
		if request.Method == "initialize" {
			w.Header().Set("Mcp-Session-Id", "session-1")
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-06-18","capabilities":{}}}`))
	}))
	defer server.Close()
	client := New(NewHTTP(server.URL + "/mcp"))
	defer client.Close()
	notifications := make(chan Notification, 1)
	client.OnNotification(func(notification Notification) { notifications <- notification })
	if _, err := client.Initialize(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case notification := <-notifications:
		if notification.Method != "notifications/tools/list_changed" {
			t.Fatalf("notification=%+v", notification)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("notification timeout")
	}
}
