// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP 传输入口测试
// +----------------------------------------------------------------------
package server

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	_ "github.com/darkerjoe/liongo/internal/oauth/static"
	mcpclient "github.com/darkerjoe/liongo/mcp/client"
)

func TestHTTPHandler(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{"transport": "http"})
	if err != nil {
		t.Fatal(err)
	}
	handler := entry.(*Entry).httpHandler(server)
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize"}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body))
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "protocolVersion") {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestHTTPHandlerGETStream(t *testing.T) {
	server, _ := testServer(t)
	entry, _ := New(map[string]any{"transport": "http"})
	recorder := httptest.NewRecorder()
	ctx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodGet, "/mcp", nil).WithContext(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		entry.(*Entry).httpHandler(server).ServeHTTP(recorder, request)
	}()
	time.Sleep(10 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("GET stream did not stop")
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d", recorder.Code)
	}
}

func TestHTTPSessionLifecycle(t *testing.T) {
	server, _ := testServer(t)
	entry, _ := New(map[string]any{"transport": "http"})
	handler := entry.(*Entry).httpHandler(server)
	initBody := `{"jsonrpc":"2.0","id":1,"method":"initialize"}`
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(initBody)))
	sessionID := recorder.Header().Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatal("missing Mcp-Session-Id")
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("missing session status=%d", recorder.Code)
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	request.Header.Set("Mcp-Session-Id", sessionID)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("session status=%d", recorder.Code)
	}
}

func TestHTTPAuthAndOrigin(t *testing.T) {
	server, _ := testServer(t)
	entry, _ := New(map[string]any{
		"transport":       "http",
		"allowed_origins": []string{"https://allowed.example"},
		"auth":            func(*http.Request) error { return fmt.Errorf("denied") },
	})
	recorder := httptest.NewRecorder()
	entry.(*Entry).httpHandler(server).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`)))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("auth status=%d", recorder.Code)
	}
	entry, _ = New(map[string]any{"transport": "http", "allowed_origins": []string{"https://allowed.example"}})
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`))
	request.Header.Set("Origin", "https://evil.example")
	recorder = httptest.NewRecorder()
	entry.(*Entry).httpHandler(server).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("origin status=%d", recorder.Code)
	}
}

func TestOAuthChallengeAndMetadata(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{
		"transport": "http",
		"oauth": &OAuthConfig{
			OAuth:                oauthGood{},
			AuthorizationServers: []string{"https://id.example"},
			Scopes:               []string{"mcp:read"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := entry.(*Entry).httpHandler(server)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", recorder.Code)
	}
	if !strings.Contains(recorder.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("challenge=%q", recorder.Header().Get("WWW-Authenticate"))
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-protected-resource", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "https://id.example") {
		t.Fatalf("metadata status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"initialize"}`))
	request.Header.Set("Authorization", "Bearer good")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("authorized status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestHTTPSessionExpires(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{"transport": "http", "session_ttl": time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	handler := entry.(*Entry).httpHandler(server)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)))
	sessionID := recorder.Header().Get("Mcp-Session-Id")
	if sessionID == "" {
		t.Fatal("missing session")
	}
	time.Sleep(5 * time.Millisecond)
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	request.Header.Set("Mcp-Session-Id", sessionID)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expired session status=%d", recorder.Code)
	}
}

func TestMCPHTTPClientEndToEnd(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{"transport": "http"})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(entry.(*Entry).httpHandler(server))
	defer httpServer.Close()

	client := mcpclient.New(mcpclient.NewHTTP(httpServer.URL + "/mcp"))
	defer client.Close()
	if _, err := client.Initialize(context.Background()); err != nil {
		t.Fatal(err)
	}
	tools, err := client.ListTools(context.Background())
	if err != nil || len(tools) != 1 || tools[0].Name != "task.read" {
		t.Fatalf("tools=%+v err=%v", tools, err)
	}
	result, err := client.CallTool(context.Background(), "task.read", map[string]any{"id": "1"})
	if err != nil || result.IsError || len(result.Content) != 1 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestMCPSSENotification(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{"transport": "http"})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(entry.(*Entry).httpHandler(server))
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, httpServer.URL+"/mcp", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := (&http.Client{}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	server.Publish("notifications/tools/list_changed", nil)
	reader := bufio.NewReader(response.Body)
	for i := 0; i < 3; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(strings.TrimSpace(line), "data:") {
			if !strings.Contains(line, "notifications/tools/list_changed") {
				t.Fatalf("line=%s", line)
			}
			return
		}
	}
	t.Fatal("notification not received")
}

func TestOAuthRejectsInvalidToken(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{
		"transport": "http",
		"oauth":     &OAuthConfig{OAuth: oauthGood{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	request.Header.Set("Authorization", "Bearer expired")
	recorder := httptest.NewRecorder()
	entry.(*Entry).httpHandler(server).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", recorder.Code)
	}
	if !strings.Contains(recorder.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("challenge=%q", recorder.Header().Get("WWW-Authenticate"))
	}
}

func TestMCPSSEMultipleClients(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{"transport": "http"})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(entry.(*Entry).httpHandler(server))
	defer httpServer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := &http.Client{}
	firstRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, httpServer.URL+"/mcp", nil)
	if err != nil {
		t.Fatal(err)
	}
	first, err := client.Do(firstRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Body.Close()
	secondRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, httpServer.URL+"/mcp", nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := client.Do(secondRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Body.Close()
	server.Publish("notifications/resources/list_changed", nil)
	for i, response := range []*http.Response{first, second} {
		reader := bufio.NewReader(response.Body)
		found := false
		for lineNo := 0; lineNo < 3; lineNo++ {
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatalf("client %d: %v", i, err)
			}
			if strings.Contains(line, "notifications/resources/list_changed") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("client %d did not receive notification", i)
		}
	}
}

func TestHTTPSessionLimit(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{"transport": "http", "max_sessions": 2})
	if err != nil {
		t.Fatal(err)
	}
	handler := entry.(*Entry).httpHandler(server)
	ids := make([]string, 0, 3)
	for i := 0; i < 3; i++ {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)))
		ids = append(ids, recorder.Header().Get("Mcp-Session-Id"))
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	request.Header.Set("Mcp-Session-Id", ids[0])
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("oldest session should be evicted, status=%d", recorder.Code)
	}
}

type oauthGood struct{}

func (oauthGood) Verify(_ context.Context, request core.OAuthRequest) (core.OAuthIdentity, error) {
	if request.Token != "good" {
		return core.OAuthIdentity{}, core.ErrOAuthTokenInvalid
	}
	return core.OAuthIdentity{Subject: "u1", TenantID: "t1"}, nil
}

func TestMCPOAuthDriverConfig(t *testing.T) {
	server, _ := testServer(t)
	entry, err := New(map[string]any{
		"transport": "http",
		"oauth": map[string]any{
			"driver": "static", "audience": "mcp",
			"config": map[string]any{
				"tokens": map[string]any{
					"good": map[string]any{"subject": "u1", "tenant": "t1", "scopes": []any{"mcp:read"}},
				},
			},
			"scopes": []any{"mcp:read"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	request.Header.Set("Authorization", "Bearer good")
	recorder := httptest.NewRecorder()
	entry.(*Entry).httpHandler(server).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
