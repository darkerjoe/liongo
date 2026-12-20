// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：entry_test.go
// +----------------------------------------------------------------------

package entrycustom

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type dispatcher func(context.Context, core.Invocation) (core.Reply, error)

func (d dispatcher) Dispatch(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
	return d(ctx, invocation)
}

func TestEntryRun(t *testing.T) {
	entry, err := New(map[string]any{"action": "demo.ping"})
	if err != nil {
		t.Fatal(err)
	}
	called := false
	err = entry.Run(context.Background(), dispatcher(func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		called = true
		if invocation.Entry != "example-entry" || invocation.Action != "demo.ping" {
			t.Fatalf("invocation=%+v", invocation)
		}
		return core.Reply{Code: "ok"}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("dispatcher was not called")
	}
}

func TestNewRequiresAction(t *testing.T) {
	if _, err := New(nil); err == nil {
		t.Fatal("missing action should fail")
	}
}
