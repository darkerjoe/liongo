// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：binding_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestBindings(t *testing.T) {
	app, err := New(Options{
		APIUseRoute: true,
		Bindings: []core.Binding{
			{Protocol: "cli", Target: "task:read", Action: "task.read"},
			{Protocol: "grpc", Operation: "Read", Target: "/task.Task/Read", Action: "task.read"},
			{Protocol: "mq", Target: "task.created", Action: "task.created"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterAction("task.read", func(context.Context, core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	reply, err := app.DispatchRoute(context.Background(), core.RouteRequest{
		Entry: "grpc", Protocol: "grpc", Operation: "Read", Target: "/task.Task/Read",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "ok" {
		t.Fatalf("reply=%+v", reply)
	}
}

func TestBindingValidation(t *testing.T) {
	app, err := New(Options{APIUseRoute: true})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.RegisterBinding(core.Binding{}); err == nil {
		t.Fatal("empty binding should fail")
	}
	if err := app.RegisterBinding(core.Binding{Protocol: "cli", Target: "x", Action: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := app.RegisterBinding(core.Binding{Protocol: "cli", Target: "x", Action: "x"}); err == nil {
		t.Fatal("duplicate binding should fail")
	}
}
