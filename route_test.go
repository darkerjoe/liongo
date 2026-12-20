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

package liongo

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type testGuard struct{ err error }

func (g testGuard) Check(context.Context, core.RouteRequest, core.RouteMatch) error { return g.err }

func TestAppDispatchRoute(t *testing.T) {
	app := newTestAppWithOptions(t, Options{})
	defer app.Close()
	if err := app.RegisterAction("task.read", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "ok", Data: invocation.Payload}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName: "task.read", ActionName: "task.read",
		Protocols: []string{"grpc"}, Operations: []string{"Read"},
		Target: "/task/{id}",
	}); err != nil {
		t.Fatal(err)
	}
	reply, err := app.DispatchRoute(context.Background(), core.RouteRequest{
		Entry: "grpc", Protocol: "grpc", Operation: "Read", Target: "/task/1",
	})
	if err != nil {
		t.Fatal(err)
	}
	params, _ := reply.Data.(map[string]string)
	if reply.Code != "ok" || params["id"] != "1" {
		t.Fatalf("reply=%+v", reply)
	}
}

func TestAppRouteGuard(t *testing.T) {
	app := newTestAppWithOptions(t, Options{})
	defer app.Close()
	want := errors.New("blocked")
	if err := app.RegisterRoute(&core.RouteSpec{
		RouteName: "blocked", ActionName: "blocked",
		Protocols: []string{"grpc"}, RouteGuards: []core.Guard{testGuard{err: want}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.DispatchRoute(context.Background(), core.RouteRequest{
		Entry: "grpc", Protocol: "grpc",
	}); !errors.Is(err, want) {
		t.Fatalf("err=%v", err)
	}
}

func TestAppRouteNotFound(t *testing.T) {
	app := newTestAppWithOptions(t, Options{})
	defer app.Close()
	if _, err := app.DispatchRoute(context.Background(), core.RouteRequest{Entry: "grpc"}); err == nil {
		t.Fatal("missing route should fail")
	}
}
