// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: App fallback 路由行为测试
// +----------------------------------------------------------------------
package liongo

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestAppFallbackOnRouteNotFound(t *testing.T) {
	var called atomic.Int32
	fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Add(1)
		body, _ := io.ReadAll(r.Body)
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write(body)
	})
	app, err := New(Options{APIUseRoute: true, Fallback: fallback})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("ok", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Data: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName: "ok", ActionName: "ok",
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/ok",
	}); err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/missing", strings.NewReader("body")))
	if recorder.Code != http.StatusTeapot || recorder.Body.String() != "body" || called.Load() != 1 {
		t.Fatalf("fallback status=%d body=%q called=%d", recorder.Code, recorder.Body.String(), called.Load())
	}

	called.Store(0)
	recorder = httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if recorder.Code != http.StatusOK || called.Load() != 0 {
		t.Fatalf("route status=%d called=%d", recorder.Code, called.Load())
	}

	recorder = httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/ok", nil))
	if recorder.Code != http.StatusMethodNotAllowed || called.Load() != 0 {
		t.Fatalf("405 status=%d called=%d", recorder.Code, called.Load())
	}

	recorder = httptest.NewRecorder()
	app.RouteHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if recorder.Code != http.StatusNotFound || called.Load() != 0 {
		t.Fatalf("route-only status=%d called=%d", recorder.Code, called.Load())
	}
}
