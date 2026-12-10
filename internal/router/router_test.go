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
	"github.com/darkerjoe/liongo/apientry"
	"github.com/darkerjoe/liongo/internal/request"
	"net/http/httptest"
	"sync"
	"testing"
)

func noopHandler(apientry.Request, apientry.Response) {}

func dispatch(method, path string, rules ...apientry.RouteArgs) (apientry.Handler, map[string]string, bool, apientry.Request) {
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

func TestCacheRespectsDomain(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/:id", Method: "GET", Handler: noopHandler})

	seed := request.NewApi(httptest.NewRecorder(), httptest.NewRequest("GET", "http://a.example/en/order/detail/1", nil))
	setup := NewRouterWithTable(table, seed)
	setup.Domain([]string{"a.example"})
	setup.Cache(60)
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	newReq := func(host string) apientry.Request {
		hr := httptest.NewRequest("GET", "/en/order/detail/1", nil)
		hr.Host = host
		return request.NewApi(httptest.NewRecorder(), hr)
	}

	// 第一次: 命中域名, 允许缓存
	if _, _, ok := NewRouterWithTable(table, newReq("a.example")).Dispatch(); !ok {
		t.Fatal("a.example 应命中")
	}
	// 第二次: 不同域名, 即使路径相同也不能命中缓存
	if _, _, ok := NewRouterWithTable(table, newReq("b.example")).Dispatch(); ok {
		t.Fatal("Domain 规则在缓存后仍应生效")
	}
}

func TestRouteTableExtensions(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/:id", Method: "GET", Handler: noopHandler})
	// 扩展直接挂在 RouteTable 上, 门面包可直接使用
	table.Domain([]string{"a.example"}).
		Default(map[string]string{"lang": "en"}).
		Cache(60)
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	newReq := func(host string) apientry.Request {
		hr := httptest.NewRequest("GET", "/en/order/detail/1", nil)
		hr.Host = host
		return request.NewApi(httptest.NewRecorder(), hr)
	}

	_, params, ok := NewRouterWithTable(table, newReq("a.example")).Dispatch()
	if !ok {
		t.Fatal("a.example 应命中")
	}
	if params["lang"] != "en" {
		t.Fatalf("Default 未生效: %v", params)
	}
	if _, _, ok := NewRouterWithTable(table, newReq("b.example")).Dispatch(); ok {
		t.Fatal("Domain 校验应拒绝 b.example")
	}
}

func TestDefaultParamsApplied(t *testing.T) {
	r := httptest.NewRequest("GET", "/en/order/detail/12", nil)
	w := httptest.NewRecorder()
	req := request.NewApi(w, r)

	rt := NewRouter(req)
	rt.Route(apientry.RouteArgs{Pattern: "/:id", Method: "GET", Handler: noopHandler})
	rt.Default(map[string]string{"lang": "en"})
	if err := rt.Builder(); err != nil {
		t.Fatal(err)
	}

	_, params, ok := rt.Dispatch()
	if !ok {
		t.Fatal("dispatch 失败")
	}
	if params["lang"] != "en" {
		t.Fatalf("默认值未生效: %v", params)
	}
	if params["id"] != "12" {
		t.Fatalf("路径参数丢失: %v", params)
	}
}

func TestDefaultParamsConcurrent(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{Pattern: "/:id", Method: "GET", Handler: noopHandler})

	seedReq := request.NewApi(httptest.NewRecorder(), httptest.NewRequest("GET", "/en/order/detail/1", nil))
	NewRouterWithTable(table, seedReq).Default(map[string]string{"lang": "en"})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := request.NewApi(httptest.NewRecorder(), httptest.NewRequest("GET", "/en/order/detail/9", nil))
			_, params, ok := NewRouterWithTable(table, req).Dispatch()
			if !ok || params["lang"] != "en" {
				t.Errorf("并发派发结果异常: ok=%v params=%v", ok, params)
			}
		}()
	}
	wg.Wait()
}

func TestDispatchExact(t *testing.T) {
	h, params, ok, _ := dispatch("GET", "/en/order/detail/list",
		apientry.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	if !ok || h == nil {
		t.Fatal("精确匹配失败")
	}
	if len(params) != 0 {
		t.Errorf("params = %v, want empty", params)
	}
}

func TestDispatchParamAndInject(t *testing.T) {
	_, params, ok, req := dispatch("GET", "/en/order/detail/get/12",
		apientry.RouteArgs{Pattern: "/get/:id", Method: "GET", Handler: noopHandler})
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
		apientry.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	if ok {
		t.Fatal("未注册路径不应命中")
	}
}

func TestDispatchSuffixTrim(t *testing.T) {
	_, _, ok, _ := dispatch("GET", "/en/order/detail/class.json",
		apientry.RouteArgs{Pattern: "/class", Method: "GET", Handler: noopHandler})
	if !ok {
		t.Fatal("带后缀的路径应命中 /class")
	}
}

func TestDispatchRootRoute(t *testing.T) {
	_, _, ok, _ := dispatch("GET", "/en/order/detail",
		apientry.RouteArgs{Pattern: "/", Method: "GET", Handler: noopHandler})
	if !ok {
		t.Fatal("根路由应匹配空的尾部路径")
	}
}

func TestDispatchMethodMismatch(t *testing.T) {
	_, _, ok, _ := dispatch("POST", "/en/order/detail/list",
		apientry.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	if ok {
		t.Fatal("方法不匹配不应命中")
	}
}

func TestDispatchCache(t *testing.T) {
	// 未调用 Cache() 时不应写缓存
	_, _, _, req := dispatch("GET", "/en/order/detail/list",
		apientry.RouteArgs{Pattern: "/list", Method: "GET", Handler: noopHandler})
	_ = req

	// 显式 Cache(60) 后, 二次派发应命中缓存且参数一致
	r := httptest.NewRequest("GET", "/en/order/detail/get/7", nil)
	w := httptest.NewRecorder()
	request2 := request.NewApi(w, r)
	rt := NewRouter(request2)
	rt.Route(apientry.RouteArgs{Pattern: "/get/:id", Method: "GET", Handler: noopHandler})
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
