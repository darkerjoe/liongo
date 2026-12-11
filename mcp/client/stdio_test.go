// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP stdio Client 集成测试
// +----------------------------------------------------------------------
package client

import (
	"context"
	"testing"
	"time"
)

func TestStdioClient(t *testing.T) {
	transport, err := NewStdio("go", "run", "../../dev/examples/mcp-server")
	if err != nil {
		t.Fatal(err)
	}
	client := New(transport)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if _, err := client.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	tools, err := client.ListTools(ctx)
	if err != nil || len(tools) != 1 || tools[0].Name != "task.read" {
		t.Fatalf("tools=%+v err=%v", tools, err)
	}
	result, err := client.CallTool(ctx, "task.read", map[string]any{"id": "1"})
	if err != nil || result.IsError {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}
