// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Redis Cluster 客户端测试
// +----------------------------------------------------------------------

package redisx

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/internal/x/redisx/redistest"
)

func slotsReply(addr string) string {
	host, port, _ := net.SplitHostPort(addr)
	return fmt.Sprintf(
		"*1\r\n*3\r\n:0\r\n:16383\r\n*3\r\n$%d\r\n%s\r\n:%s\r\n$40\r\n0123456789012345678901234567890123456789\r\n",
		len(host), host, port,
	)
}

func TestSlotCRC16(t *testing.T) {
	// 与 Redis 官方一致: "foo" -> 12182, "{user1000}.following" 与 "user1000" 同槽
	if got := Slot("foo"); got != 12182 {
		t.Errorf("Slot(foo) = %d, want 12182", got)
	}
	if Slot("{user1000}.following") != Slot("user1000") {
		t.Error("hash tag 应映射到同一槽")
	}
	if Slot("a") == Slot("b") {
		t.Error("不同 key 不应同槽")
	}
}

func TestCommandKey(t *testing.T) {
	cases := []struct {
		args []any
		want string
	}{
		{[]any{"GET", "user:1"}, "user:1"},
		{[]any{"SET", "user:1", "v"}, "user:1"},
		{[]any{"XADD", "stream:1", "*", "f", "v"}, "stream:1"},
		{[]any{"XGROUP", "CREATE", "stream:1", "g", "0"}, "stream:1"},
		{[]any{"XREADGROUP", "GROUP", "g", "c", "STREAMS", "stream:1", ">"}, "stream:1"},
		{[]any{"XACK", "stream:1", "g", "1-0"}, "stream:1"},
		{[]any{"PING"}, ""},
	}
	for _, item := range cases {
		if got := commandKey(item.args); got != item.want {
			t.Errorf("commandKey(%v) = %q, want %q", item.args, got, item.want)
		}
	}
}

func TestParseRedirect(t *testing.T) {
	kind, addr, slot, ok := parseRedirect("MOVED 3999 127.0.0.1:6381")
	if !ok || kind != "MOVED" || addr != "127.0.0.1:6381" || slot != 3999 {
		t.Fatalf("parse = %s %s %d %v", kind, addr, slot, ok)
	}
	if _, _, _, ok := parseRedirect("ERR bad"); ok {
		t.Error("非重定向错误不应解析成功")
	}
}

func TestClusterBasic(t *testing.T) {
	server := redistest.Start(t)
	server.ClusterSlots = slotsReply(server.Addr)
	defer server.Close()

	cluster := NewCluster(ClusterConfig{Addrs: []string{server.Addr}, Timeout: time.Second})
	defer cluster.Close()
	ctx := context.Background()

	if err := cluster.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	if _, err := cluster.Do(ctx, "SET", "k", "v"); err != nil {
		t.Fatalf("SET: %v", err)
	}
	reply, err := cluster.Do(ctx, "GET", "k")
	if err != nil || reply != "v" {
		t.Fatalf("GET = %v, %v", reply, err)
	}
}

func TestClusterMovedRedirect(t *testing.T) {
	nodeA := redistest.Start(t)
	nodeB := redistest.Start(t)
	defer nodeA.Close()
	defer nodeB.Close()

	nodeA.ClusterSlots = slotsReply(nodeA.Addr)
	nodeB.ClusterSlots = slotsReply(nodeB.Addr)
	// A 把 k 重定向到 B
	nodeA.Moved["k"] = nodeB.Addr
	nodeB.Set("k", "from-b", 0)

	cluster := NewCluster(ClusterConfig{Addrs: []string{nodeA.Addr}, Timeout: time.Second})
	defer cluster.Close()

	reply, err := cluster.Do(context.Background(), "GET", "k")
	if err != nil {
		t.Fatalf("GET after MOVED: %v", err)
	}
	if text, ok := reply.(string); !ok || !strings.Contains(text, "from-b") {
		t.Fatalf("reply = %v", reply)
	}
}
