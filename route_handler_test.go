// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：route_handler_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestRouteHandler(t *testing.T) {
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Data: map[string]any{"ok": true}}, nil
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
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body)
	}
}
