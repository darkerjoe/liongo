// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP HTTP Client 示例
// +----------------------------------------------------------------------
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/darkerjoe/liongo/v8/mcp/client"
)

func main() {
	endpoint := os.Getenv("LIONGO_MCP_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://127.0.0.1:8090/mcp"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	mcp := client.New(client.NewHTTP(endpoint))
	defer mcp.Close()
	info, err := mcp.Initialize(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("server=%v protocol=%s\n", info.ServerInfo["name"], info.ProtocolVersion)
	tools, err := mcp.ListTools(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, tool := range tools {
		fmt.Printf("tool=%s %s\n", tool.Name, tool.Description)
	}
	result, err := mcp.CallTool(ctx, "task.read", map[string]any{"id": "1"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("result=%+v\n", result)
}
