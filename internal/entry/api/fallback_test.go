// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: API Entry fallback 测试
// +----------------------------------------------------------------------
package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type routeFake struct{}

func (routeFake) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, nil
}

func (routeFake) DispatchRoute(context.Context, core.RouteRequest) (core.Reply, error) {
	return core.Reply{}, core.ErrRouteNotFound
}

func TestAPIRouteFallback(t *testing.T) {
	fallback := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("fallback"))
	})
	entry, err := New(map[string]any{
		"addr": ":0", "use_route": true, "fallback": http.Handler(fallback),
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := entry.(*Entry).handler(routeFake{})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if recorder.Code != http.StatusAccepted || recorder.Body.String() != "fallback" {
		t.Fatalf("status=%d body=%q", recorder.Code, recorder.Body.String())
	}
}
