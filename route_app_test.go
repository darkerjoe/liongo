// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：route_app_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestNewRouteOnlyApp(t *testing.T) {
	app, err := New(Options{APIUseRoute: true, CLIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName: "ping", ActionName: "ping",
		Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/ping",
	}); err != nil {
		t.Fatal(err)
	}
	reply, err := app.DispatchRoute(context.Background(), core.RouteRequest{
		Entry: "api", Protocol: "http", Operation: "GET", Target: "/ping",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "ok" {
		t.Fatalf("reply=%+v", reply)
	}
}
