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
package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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
