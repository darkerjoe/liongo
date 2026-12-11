# http-authz

HTTP + SQLite + Authz + Route Guard 综合示例。

```bash
go run ./dev/examples/http-authz
curl http://127.0.0.1:8085/task/1
```

流程：

```text
HTTP
  -> RouteRequest
  -> AuthzGuard
  -> Action
  -> Reply
```

示例使用 SQLite 内存库（单连接），启动时建表并授予：

```text
t1/user/u1 -> route:/task/1 -> task.read
```
