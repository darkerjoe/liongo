// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP stdio server 示例
// +----------------------------------------------------------------------
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	coremcp "github.com/darkerjoe/liongo/v8/mcp"
)

func main() {
	app, err := liongo.New(liongo.Options{
		APIUseRoute: true,
		Entries: map[string]map[string]any{
			"mcp": {"transport": "stdio", "server_name": "liongo-demo", "server_version": "1.0.0"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	if err := app.RegisterAction("task.read", func(_ context.Context, invocation core.Invocation) (core.Reply, error) {
		return core.Reply{Data: map[string]any{"id": "1", "payload": invocation.Payload}}, nil
	}); err != nil {
		log.Fatal(err)
	}
	if err := app.RegisterTool(coremcp.Tool{
		Name:        "task.read",
		Description: "Read a demo task by id",
		Action:      "task.read",
		ReadOnly:    true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["id"],
			"properties": {"id": {"type": "string"}}
		}`),
	}); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := app.Entry("mcp").Run(ctx); err != nil {
		log.Fatal(err)
	}
}
