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

package cli

import (
	"context"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type routeDispatcher func(context.Context, core.RouteRequest) (core.Reply, error)

func (f routeDispatcher) Dispatch(ctx context.Context, _ core.Invocation) (core.Reply, error) {
	return core.Reply{}, nil
}
func (f routeDispatcher) DispatchRoute(ctx context.Context, request core.RouteRequest) (core.Reply, error) {
	return f(ctx, request)
}

func TestUseRoute(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"app", "task:read", "--id=1"}
	entry, err := New(map[string]any{"use_route": true})
	if err != nil {
		t.Fatal(err)
	}
	err = entry.Run(context.Background(), routeDispatcher(func(_ context.Context, request core.RouteRequest) (core.Reply, error) {
		if request.Operation != "task:read" || request.Params["id"] != "1" {
			t.Fatalf("request=%+v", request)
		}
		return core.Reply{Code: "ok"}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
}
