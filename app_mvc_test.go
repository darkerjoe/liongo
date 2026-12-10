// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 装配层 Fallback 与 MVC 集成测试
// +----------------------------------------------------------------------
package liongo

import (
	"github.com/darkerjoe/liongo/apientry"
	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
	"net/http/httptest"
	"strings"
	"testing"
)

type fallbackController struct{}

func (c *fallbackController) List(ctx *mvc.Context) (any, error) {
	return map[string]any{"via": "mvc", "arg": ctx.Arg(0)}, nil
}

func TestAppFallbackMVC(t *testing.T) {
	table := NewRouteTable()
	table.Route(apientry.RouteArgs{
		Pattern: "/ping",
		Method:  "GET",
		Handler: func(req apientry.Request, res apientry.Response) {
			_ = res.SetCode(200).SetData("pong").Send()
		},
	})
	if err := table.Builder(); err != nil {
		t.Fatal(err)
	}

	dispatcher := mvc.New(mvc.Options{View: view.NewJSON()})
	dispatcher.Controller("order", &fallbackController{})

	app, err := New(Options{Table: table, Fallback: dispatcher.Handler()})
	if err != nil {
		t.Fatal(err)
	}
	handler := app.Handler()

	// 显式路由优先
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/en/app/demo/ping", nil))
	if recorder.Code != 200 || recorder.Body.String() != "pong" {
		t.Fatalf("route status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	// 未命中时回退 MVC: /en/order/list/2026
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/en/order/list/2026", nil))
	if recorder.Code != 200 {
		t.Fatalf("fallback status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"via":"mvc"`) || !strings.Contains(recorder.Body.String(), `"2026"`) {
		t.Fatalf("fallback body = %s", recorder.Body.String())
	}
}
