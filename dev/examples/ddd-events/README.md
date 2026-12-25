# ddd-events

最小的事件流 / Projection / Projector 示例（内存实现）。

```bash
go run ./dev/examples/ddd-events
```

输出：

```text
processed=2 counter=5 checkpoint=2
```

说明：

```text
本示例使用 eventstore.NewMemory 与 projection.NewMemoryCheckpoints
用于展示事件流和 projector 的基本契约
生产环境使用 MySQL eventstream + checkpoint/failure store + Repository.Save
```

相关文档：

```text
C:\doc-workspace\liongo\ADR\0001-ddd-event-stream-projection.md
C:\doc-workspace\liongo\05-接口契约.md §3.8
```
