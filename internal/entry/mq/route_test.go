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

package mq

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

func TestUseRoute(t *testing.T) {
	consumer := &fakeConsumer{message: Message{ID: "m1", Topic: "tasks", Action: "task.created"}}
	entry, err := New(map[string]any{"consumer": consumer, "use_route": true})
	if err != nil {
		t.Fatal(err)
	}
	err = entry.Run(context.Background(), routeDispatcher(func(_ context.Context, request core.RouteRequest) (core.Reply, error) {
		if request.Operation != "task.created" || request.Attributes["mq.message_id"] != "m1" {
			t.Fatalf("request=%+v", request)
		}
		return core.Reply{Code: "ok"}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !consumer.ack {
		t.Fatal("message was not acked")
	}
}
