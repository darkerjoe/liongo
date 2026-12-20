// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：route_status_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func newStatusApp(t *testing.T) *App {
	t.Helper()
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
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
	return app
}

func TestRouteHandlerNotFound(t *testing.T) {
	app := newStatusApp(t)
	defer app.Close()
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status=%d", recorder.Code)
	}
}

func TestRouteHandlerDoesNotLeakErrors(t *testing.T) {
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("fail", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{}, errors.New("secret database detail")
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName: "fail", ActionName: "fail",
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/fail",
	}); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/fail", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "secret") {
		t.Fatalf("body leaked error: %s", recorder.Body.String())
	}
}

func TestRouteHandlerMethodNotAllowed(t *testing.T) {
	app := newStatusApp(t)
	defer app.Close()
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/ping", nil))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", recorder.Code)
	}
	if allow := recorder.Header().Get("Allow"); allow != "GET" {
		t.Fatalf("Allow=%q", allow)
	}
}
