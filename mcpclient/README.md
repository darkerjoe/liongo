# mcpclient

Liongo MCP Client 最小实现。

## HTTP

```go
client := mcpclient.New(mcpclient.NewHTTP("http://127.0.0.1:8090/mcp"))
defer client.Close()

info, err := client.Initialize(ctx)
tools, err := client.ListTools(ctx)
result, err := client.CallTool(ctx, "task.read", map[string]any{"id": "1"})
```

## stdio

```go
transport, err := mcpclient.NewStdio("go", "run", "./dev/examples/mcp-server")
client := mcpclient.New(transport)
defer client.Close()
```

## 已支持

```text
initialize
tools/list（自动翻页）
tools/call
```

## 未支持

```text
resources
prompts
sampling
roots
elicitation
```
