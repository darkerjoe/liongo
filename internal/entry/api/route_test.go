// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：route_test.go
// +----------------------------------------------------------------------

package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type routeDispatcher func(context.Context, core.RouteRequest) (core.Reply, error)

func (f routeDispatcher) Dispatch(ctx context.Context, _ core.Invocation) (core.Reply, error) {
	return core.Reply{}, errors.New("not used")
}
func (f routeDispatcher) DispatchRoute(ctx context.Context, request core.RouteRequest) (core.Reply, error) {
	return f(ctx, request)
}

func TestUseRoute(t *testing.T) {
	entry, err := New(map[string]any{"addr": "127.0.0.1:0", "use_route": true})
	if err != nil {
		t.Fatal(err)
	}
	handler := entry.(*Entry).handler(routeDispatcher(func(_ context.Context, request core.RouteRequest) (core.Reply, error) {
		if request.Target != "/task/1" || request.Operation != "GET" {
			t.Fatalf("request=%+v", request)
		}
		return core.Reply{Code: "201", Data: map[string]any{"ok": true}}, nil
	}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/task/1", nil))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body)
	}
}
