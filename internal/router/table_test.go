// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 进程级路由表单元测试与基准
// +----------------------------------------------------------------------
package router

import (
	"fmt"
	"github.com/darkerjoe/liongo/apientry"
	"github.com/darkerjoe/liongo/internal/request"
	"net/http/httptest"
	"testing"
)

func newTestTable(t *testing.T) *RouteTable {
	t.Helper()
	tb := NewRouteTable()
	tb.Route(apientry.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	tb.Route(apientry.RouteArgs{Pattern: "/get/:id", Method: "GET", Handler: noopHandler})
	if err := tb.Builder(); err != nil {
		t.Fatalf("Builder() error: %v", err)
	}
	return tb
}

func TestRouteTableSharedAcrossRequests(t *testing.T) {
	tb := newTestTable(t)

	tests := []struct {
		path string
		id   string
	}{
		{"/en/order/detail/get/1", "1"},
		{"/en/order/detail/get/2", "2"},
		{"/zh/order/detail/get/3", "3"},
	}
	for _, tc := range tests {
		r := httptest.NewRequest("GET", tc.path, nil)
		req := request.NewApi(httptest.NewRecorder(), r)
		rt := NewRouterWithTable(tb, req)
		_, params, ok := rt.Dispatch()
		if !ok {
			t.Fatalf("path %s 未命中", tc.path)
		}
		if params["id"] != tc.id {
			t.Errorf("path %s params[id] = %q, want %q", tc.path, params["id"], tc.id)
		}
	}
}

func TestAddRouteWithOptions(t *testing.T) {
	tb := NewRouteTable()
	tb.RegisterHandler("x", noopHandler)
	tb.AddRoute("/x", "GET", noopHandler, &apientry.RouteOptions{Ext: []string{"json"}})
	if err := tb.Builder(); err != nil {
		t.Fatal(err)
	}

	req := request.NewApi(httptest.NewRecorder(), httptest.NewRequest("GET", "/en/order/detail/x.json", nil))
	rt := NewRouterWithTable(tb, req)
	if _, _, ok := rt.Dispatch(); !ok {
		t.Fatal("x.json should match")
	}

	req = request.NewApi(httptest.NewRecorder(), httptest.NewRequest("GET", "/en/order/detail/x", nil))
	rt = NewRouterWithTable(tb, req)
	if _, _, ok := rt.Dispatch(); ok {
		t.Fatal("x should not match ext=json")
	}
}

func TestRouteTableBuilderIdempotent(t *testing.T) {
	tb := newTestTable(t)
	if err := tb.Builder(); err != nil {
		t.Fatalf("二次 Builder() error: %v", err)
	}
	if !tb.IsBuilt() {
		t.Error("IsBuilt() = false")
	}
}

func TestRouteTableAddAfterBuildPanics(t *testing.T) {
	tb := newTestTable(t)
	defer func() {
		if recover() == nil {
			t.Error("Builder() 之后再 Route() 应 panic")
		}
	}()
	tb.Route(apientry.RouteArgs{Pattern: "/x", Method: "GET", Handler: noopHandler})
}

func BenchmarkDispatchSharedTable(b *testing.B) {
	tb := NewRouteTable()
	for i := 0; i < 100; i++ {
		tb.Route(apientry.RouteArgs{
			Pattern: fmt.Sprintf("/r%d/:id", i),
			Method:  "GET",
			Handler: noopHandler,
		})
	}
	if err := tb.Builder(); err != nil {
		b.Fatal(err)
	}

	r := httptest.NewRequest("GET", "/en/order/detail/r99/42", nil)
	req := request.NewApi(httptest.NewRecorder(), r)
	rt := NewRouterWithTable(tb, req)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, ok := rt.Dispatch(); !ok {
			b.Fatal("dispatch miss")
		}
	}
}

func BenchmarkDispatchRebuild(b *testing.B) {
	// 对照: 每请求重建路由树(改造前的行为)
	rules := make([]apientry.RouteArgs, 0, 100)
	for i := 0; i < 100; i++ {
		rules = append(rules, apientry.RouteArgs{
			Pattern: fmt.Sprintf("/r%d/:id", i),
			Method:  "GET",
			Handler: noopHandler,
		})
	}
	r := httptest.NewRequest("GET", "/en/order/detail/r99/42", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := request.NewApi(httptest.NewRecorder(), r)
		rt := NewRouter(req)
		for _, rule := range rules {
			rt.Route(rule)
		}
		if err := rt.Builder(); err != nil {
			b.Fatal(err)
		}
		if _, _, ok := rt.Dispatch(); !ok {
			b.Fatal("dispatch miss")
		}
	}
}
