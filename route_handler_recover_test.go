// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：route_handler_recover_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestAppHandlerRecoversPanic(t *testing.T) {
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("panic", func(context.Context, core.Invocation) (core.Reply, error) {
		panic("boom")
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName: "panic", ActionName: "panic",
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/panic",
	}); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body)
	}
}

func TestAppHandlerAppliesMiddleware(t *testing.T) {
	app, err := New(Options{
		APIUseRoute: true,
		Middleware: []func(http.Handler) http.Handler{
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("X-Middleware", "1")
					next.ServeHTTP(w, r)
				})
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Data: "pong"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName: "ping", ActionName: "ping",
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/ping",
	}); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if recorder.Header().Get("X-Middleware") != "1" || recorder.Code != http.StatusOK {
		t.Fatalf("status=%d headers=%v", recorder.Code, recorder.Header())
	}
}
