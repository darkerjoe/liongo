// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：dispatch_test.go
// +----------------------------------------------------------------------

package grpc

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type routeDispatcher func(context.Context, core.RouteRequest) (core.Reply, error)

func (f routeDispatcher) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, nil
}
func (f routeDispatcher) DispatchRoute(ctx context.Context, request core.RouteRequest) (core.Reply, error) {
	return f(ctx, request)
}

func TestDispatch(t *testing.T) {
	reply, err := DispatchRoute(context.Background(), routeDispatcher(func(_ context.Context, request core.RouteRequest) (core.Reply, error) {
		if request.Operation != "/task.Task/Read" {
			t.Fatalf("request=%+v", request)
		}
		return core.Reply{Code: "ok"}, nil
	}), Request{Method: "/task.Task/Read"})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "ok" {
		t.Fatalf("reply=%+v", reply)
	}
}
