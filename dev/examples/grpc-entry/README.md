# grpc-entry

最小可运行 gRPC Entry 示例。

```bash
go run ./dev/examples/grpc-entry
```

- 真实 `grpc.Server`；
- `/demo.Demo/Ping` 通过 `core.Binding` 映射到 `ping`；
- 不需要 proto 生成，示例用 `emptypb.Empty`。
