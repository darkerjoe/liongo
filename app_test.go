// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 装配层单元测试
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"encoding/json"
	"github.com/darkerjoe/liongo/apientry"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/request"
)

func newTestApp(t *testing.T, rules []apientry.RouteArgs, mw ...func(http.Handler) http.Handler) *App {
	t.Helper()
	table := NewRouteTable()
	for _, rule := range rules {
		table.Route(rule)
	}
	if err := table.Builder(); err != nil {
		t.Fatalf("Builder() error: %v", err)
	}
	app, err := New(Options{Table: table, Middleware: mw})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	return app
}

func TestAppHandlerFallbackSend(t *testing.T) {
	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
			res.SetCode(http.StatusOK).SetData("pong") // 不调用 Send, 由装配层兜底
		},
	}})

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/en/app/demo/ping", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if got := w.Body.String(); got != "pong" {
		t.Errorf("body = %q, want pong", got)
	}
}

func TestAppHandlerNotFound(t *testing.T) {
	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {},
	}})

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/en/app/demo/nope", nil))

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestAppHandlerPanicRecovered(t *testing.T) {
	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/boom",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {
			panic("boom")
		},
	}})

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/en/app/demo/boom", nil))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}

func TestAppHandlerBodyTooLarge(t *testing.T) {
	old := request.MaxBodySize
	request.SetMaxBodySize(16)
	defer request.SetMaxBodySize(old)

	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/create",
		Method:  "POST",
		Handler: func(apientry.Request, apientry.Response) {
			t.Error("超限请求不应进入 handler")
		},
	}})

	body := `{"name":"` + strings.Repeat("x", 100) + `"}`
	req := httptest.NewRequest("POST", "/en/app/demo/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("status = %d, want 413", w.Code)
	}
}

func TestAppErrorEnvelope(t *testing.T) {
	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {},
	}})

	req := httptest.NewRequest("GET", "/en/app/demo/nope", nil)
	req.Header.Set("X-Request-Id", "trace-app")
	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, req)

	var env core.Envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v, body=%s", err, w.Body.String())
	}
	if env.Code != 40400 || env.Message != "Not Found" || env.Data != nil {
		t.Fatalf("envelope = %+v", env)
	}
	if env.TraceID != "trace-app" {
		t.Fatalf("trace_id = %q", env.TraceID)
	}
}

func TestAppPanicEnvelope(t *testing.T) {
	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/boom",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {
			panic("boom")
		},
	}})

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/en/app/demo/boom", nil))

	var env core.Envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v, body=%s", err, w.Body.String())
	}
	if env.Code != 50000 || env.Message != "internal server error" {
		t.Fatalf("envelope = %+v", env)
	}
}

func TestAppBodyTooLargeEnvelope(t *testing.T) {
	old := request.MaxBodySize
	request.SetMaxBodySize(16)
	defer request.SetMaxBodySize(old)

	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/create",
		Method:  "POST",
		Handler: func(apientry.Request, apientry.Response) {
			t.Error("超限请求不应进入 handler")
		},
	}})

	body := `{"name":"` + strings.Repeat("x", 100) + `"}`
	req := httptest.NewRequest("POST", "/en/app/demo/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, req)

	var env core.Envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v, body=%s", err, w.Body.String())
	}
	if env.Code != 41300 {
		t.Fatalf("envelope = %+v", env)
	}
}

func TestAppErrorEnvelopeLocalized(t *testing.T) {
	lang, err := NewLang("texter", nil)
	if err != nil {
		t.Fatal(err)
	}

	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	app, err := New(Options{Table: table, Lang: lang})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/en/app/demo/nope", nil)
	req.Header.Set("Accept-Language", "zh-CN")
	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, req)

	var env core.Envelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v, body=%s", err, w.Body.String())
	}
	if env.Code != 40400 || env.Message != "资源不存在" {
		t.Fatalf("envelope = %+v", env)
	}
}

func TestAppHandlerHealthz(t *testing.T) {
	app := newTestApp(t, []apientry.RouteArgs{{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {},
	}})

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "ok") {
		t.Errorf("body = %q", w.Body.String())
	}
}

func TestAppMiddleware(t *testing.T) {
	app := newTestApp(t,
		[]apientry.RouteArgs{{
			Pattern: "/ping",
			Method:  "GET",
			Handler: func(apientry.Request, apientry.Response) {},
		}},
		func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-MW", "1")
				next.ServeHTTP(w, r)
			})
		},
	)

	w := httptest.NewRecorder()
	app.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/en/app/demo/ping", nil))

	if got := w.Header().Get("X-MW"); got != "1" {
		t.Errorf("X-MW = %q, want 1", got)
	}
}

func TestAppRunShutdown(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(apientry.Request, apientry.Response) {},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}
	app, err := New(Options{Addr: "127.0.0.1:0", Table: table, ShutdownTimeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run() error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() 未在超时内退出")
	}
}

func TestAppRequiresBuiltTable(t *testing.T) {
	if _, err := New(Options{Table: NewRouteTable()}); err == nil {
		t.Error("未构建的路由表应返回错误")
	}
	if _, err := New(Options{}); err == nil {
		t.Error("缺少 Table 应返回错误")
	}
}
