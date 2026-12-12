// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP Server 性能基准
// +----------------------------------------------------------------------
package server

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/core"
	coremcp "github.com/darkerjoe/liongo/mcp"
)

func BenchmarkServerToolCall(b *testing.B) {
	app := &fakeApp{reply: core.Reply{Data: map[string]any{"ok": true}}}
	provider := fakeProvider{tools: []coremcp.Tool{{Name: "task.read", Action: "task.read", InputSchema: []byte(`{"type":"object"}`)}}}
	server := NewServer(app, provider, "bench", "1.0.0")
	raw := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task.read","arguments":{"id":"1"}}}`)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if response := server.Handle(context.Background(), raw); response == nil || response.Error != nil {
			b.Fatal("tool call failed")
		}
	}
}
