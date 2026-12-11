# mq-entry

最小可运行 MQ Entry 示例。

```bash
go run ./dev/examples/mq-entry
```

- 使用 `mq.Consumer` 接口注入 Consumer；
- `tasks` topic 通过 `core.Binding` 映射到 `task.created`；
- Reply 控制 ack/retry。
