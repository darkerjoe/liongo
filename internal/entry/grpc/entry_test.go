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

package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"google.golang.org/grpc"
)

func TestNewRequiresRegister(t *testing.T) {
	if _, err := New(map[string]any{"addr": "127.0.0.1:0"}); err == nil {
		t.Fatal("missing register should fail")
	}
	if _, err := New(map[string]any{"register": RegisterFunc(func(*grpc.Server, core.Dispatcher) {})}); err == nil {
		t.Fatal("missing addr should fail")
	}
}

func TestRunShutdown(t *testing.T) {
	entry, err := New(map[string]any{
		"addr": "127.0.0.1:0",
		"register": RegisterFunc(func(*grpc.Server, core.Dispatcher) {
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := entry.Run(ctx, nil); err != nil {
		t.Fatal(err)
	}
}
