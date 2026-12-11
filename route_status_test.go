package liongo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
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

func TestRouteHandlerMethodNotAllowed(t *testing.T) {
	app := newStatusApp(t)
	defer app.Close()
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/ping", nil))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", recorder.Code)
	}
}
