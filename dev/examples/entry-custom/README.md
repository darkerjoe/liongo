# 自定义 Entry 示例

本示例只 import：

```text
github.com/darkerjoe/liongo/core
```

不 import：

```text
github.com/darkerjoe/liongo
internal/**
```

## 注册

```go
core.RegisterEntry("example-entry", New)
```

## 使用

```go
app.Entry("example-entry").Run(ctx)
```

或在启动时配置：

```go
app, _ := liongo.New(liongo.Options{
    Entries: map[string]map[string]any{
        "example-entry": {"action": "demo.ping"},
    },
})
app.Entry("example-entry").Run(ctx)
```

## 约束

- `Entry` 只负责传输/生命周期；
- 业务调用统一 `app.Dispatch(ctx, Invocation)`；
- 入口专属字段写入 `Attributes`；
- 不得依赖框架 `internal/**`。
