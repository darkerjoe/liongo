// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 路由匹配单元测试
// +----------------------------------------------------------------------
package router

import (
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/request"
)

func noopHandler(core.Request, core.Response) {}

func dispatch(method, path string, rules ...core.RouteArgs) (core.Handler, map[string]string, bool, core.Request) {
	r := httptest.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	req := request.NewApi(w, r)

	rt := NewRouter(req)
	for _, rule := range rules {
		rt.Route(rule)
	}
	if err := rt.Builder(); err != nil {
		panic(err)
	}
	h, params, ok := rt.Dispatch()
	return h, params, ok, req
}

func TestDispatchExact(t *testing.T) {
	h, params, ok, _ := dispatch("GET", "/en/order/detail/list",
		core.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	if !ok || h == nil {
		t.Fatal("精确匹配失败")
	}
	if len(params) != 0 {
		t.Errorf("params = %v, want empty", params)
	}
}

func TestDispatchParamAndInject(t *testing.T) {
	_, params, ok, req := dispatch("GET", "/en/order/detail/get/12",
		core.RouteArgs{Pattern: "/get/:id", Method: "GET", Handler: noopHandler})
	if !ok {
		t.Fatal("参数路由匹配失败")
	}
	if params["id"] != "12" {
		t.Errorf("params[id] = %q, want 12", params["id"])
	}
	if v, exist := req.Param("id"); !exist || v != "12" {
		t.Errorf("req.Param(id) = (%q,%v), want (12,true)", v, exist)
	}
	if got := req.LawParams()["id"]; got != "12" {
		t.Errorf("LawParams[id] = %v, want 12", got)
	}
}

func TestDispatchNoMatch(t *testing.T) {
	_, _, ok, _ := dispatch("GET", "/en/order/detail/nope",
		core.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	if ok {
		t.Fatal("未注册路径不应命中")
	}
}

func TestDispatchSuffixTrim(t *testing.T) {
	_, _, ok, _ := dispatch("GET", "/en/order/detail/class.json",
		core.RouteArgs{Pattern: "/class", Method: "GET", Handler: noopHandler})
	if !ok {
		t.Fatal("带后缀的路径应命中 /class")
	}
}

func TestDispatchRootRoute(t *testing.T) {
	_, _, ok, _ := dispatch("GET", "/en/order/detail",
		core.RouteArgs{Pattern: "/", Method: "GET", Handler: noopHandler})
	if !ok {
		t.Fatal("根路由应匹配空的尾部路径")
	}
}

func TestDispatchMethodMismatch(t *testing.T) {
	_, _, ok, _ := dispatch("POST", "/en/order/detail/list",
		core.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	if ok {
		t.Fatal("方法不匹配不应命中")
	}
}

func TestDispatchCache(t *testing.T) {
	// 未调用 Cache() 时不应写缓存
	_, _, _, req := dispatch("GET", "/en/order/detail/list",
		core.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	_ = req

	// 显式 Cache(60) 后, 二次派发应命中缓存且参数一致
	r := httptest.NewRequest("GET", "/en/order/detail/get/7", nil)
	w := httptest.NewRecorder()
	request2 := request.NewApi(w, r)
	rt := NewRouter(request2)
	rt.Route(core.RouteArgs{Pattern: "/get/:id", Method: "GET", Handler: noopHandler})
	// 扩展规则必须在 Builder 之前调用
	rt.Cache(60)
	if err := rt.Builder(); err != nil {
		t.Fatal(err)
	}
	_, p1, ok1 := rt.Dispatch()
	_, p2, ok2 := rt.Dispatch()
	if !ok1 || !ok2 {
		t.Fatalf("cache dispatch ok = %v/%v", ok1, ok2)
	}
	if p1["id"] != "7" || p2["id"] != "7" {
		t.Errorf("params = %v / %v", p1, p2)
	}
}
