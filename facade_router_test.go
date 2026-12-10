// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 门面包路由表扩展 API 测试
// +----------------------------------------------------------------------
package liongo

import (
	"github.com/darkerjoe/liongo/apientry"
	"github.com/darkerjoe/liongo/internal/request"
	"net/http/httptest"
	"testing"
)

func TestFacadeRouteTableExtensions(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {},
	})
	// 外部使用方式: 直接在 RouteTable 上链式设置扩展
	table.Ext([]string{"json"}).Default(map[string]string{"lang": "en"})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	hr := httptest.NewRequest("GET", "/en/app/demo/ping.json", nil)
	req := request.NewApi(httptest.NewRecorder(), hr)
	rt, err := NewRouterWithTable(table, req)
	if err != nil {
		t.Fatal(err)
	}
	_, params, ok := rt.Dispatch()
	if !ok {
		t.Fatal("应命中 .json 路由")
	}
	if params["lang"] != "en" {
		t.Fatalf("Default 未生效: %v", params)
	}
}
