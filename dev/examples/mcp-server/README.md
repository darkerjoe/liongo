# mcp-server

最小 MCP stdio Server 示例。

```bash
go run ./dev/examples/mcp-server
```

协议输入示例：

```json
{"jsonrpc":"2.0","id":1,"method":"initialize"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"task.read","arguments":{"id":"1"}}}
```

MCP Client 可按 stdio 方式启动该进程并发送 JSON-RPC。
