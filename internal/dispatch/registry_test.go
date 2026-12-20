// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：registry_test.go
// +----------------------------------------------------------------------

package dispatch

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestRegistryDispatch(t *testing.T) {
	registry := New()
	err := registry.Register("task.read", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		return core.Reply{Code: "ok", Data: invocation.Action}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	reply, err := registry.Dispatch(context.Background(), core.Invocation{Action: "task.read"})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Code != "ok" || reply.Data != "task.read" {
		t.Fatalf("reply=%+v", reply)
	}
	if _, err := registry.Dispatch(context.Background(), core.Invocation{Action: "missing"}); !errors.Is(err, ErrActionNotFound) {
		t.Fatalf("err=%v", err)
	}
}

func TestRegistryDuplicate(t *testing.T) {
	registry := New()
	handler := func(context.Context, core.Invocation) (core.Reply, error) { return core.Reply{}, nil }
	if err := registry.Register("a", handler); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("a", handler); err == nil {
		t.Fatal("duplicate action should fail")
	}
}
