package main

import (
	"github.com/darkerjoe/liongo/internal/entry/api"
	_ "github.com/darkerjoe/liongo/internal/request"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testRequest(t *testing.T, remote string) api.Request {
	t.Helper()
	httpReq := httptest.NewRequest(http.MethodGet, "http://example.com/en/system/health/outbox", nil)
	httpReq.RemoteAddr = remote
	req, err := api.NewRequest("api", httpReq, httptest.NewRecorder())
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func TestOpsAllowedLoopback(t *testing.T) {
	if !opsAllowed(testRequest(t, "127.0.0.1:1234"), "") {
		t.Fatal("本机应允许")
	}
	if opsAllowed(testRequest(t, "8.8.8.8:1234"), "") {
		t.Fatal("外部地址应拒绝")
	}
}

func TestOpsAllowedToken(t *testing.T) {
	req := testRequest(t, "8.8.8.8:1234")
	req.HR().Header.Set("X-Ops-Token", "secret")
	if !opsAllowed(req, "secret") {
		t.Fatal("token 正确应允许")
	}
	if opsAllowed(req, "wrong") {
		t.Fatal("token 错误应拒绝")
	}
}
