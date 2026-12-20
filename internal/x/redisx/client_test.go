// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: RESP 客户端测试
// +----------------------------------------------------------------------

package redisx

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/internal/x/redisx/redistest"
)

func TestClientBasic(t *testing.T) {
	server := redistest.Start(t)
	defer server.Close()

	client := New(Config{Addr: server.Addr, Timeout: time.Second})
	defer client.Close()
	ctx := context.Background()

	if err := client.Ping(ctx); err != nil {
		t.Fatalf("Ping error: %v", err)
	}
	if _, err := client.Do(ctx, "SET", "k", "v"); err != nil {
		t.Fatalf("SET error: %v", err)
	}
	reply, err := client.Do(ctx, "GET", "k")
	if err != nil || reply != "v" {
		t.Fatalf("GET = %v, %v", reply, err)
	}
	if _, err := client.Do(ctx, "GET", "missing"); !errors.Is(err, ErrNil) {
		t.Fatalf("GET missing err = %v, want ErrNil", err)
	}
	reply, err = client.Do(ctx, "DEL", "k")
	if err != nil || reply.(int64) != 1 {
		t.Fatalf("DEL = %v, %v", reply, err)
	}
}
