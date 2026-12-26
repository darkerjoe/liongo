# DDD Task Reference

一个可运行的完整 DDD 参考流程：

```text
Task 聚合（EntityBase + version + RecordEvent）
  -> Repository.Save（聚合 + 事件流 + 乐观锁）
  -> EventStore（SQLite）
  -> Projector（checkpoint + failure store）
  -> TaskView 读模型
```

## 运行

```bash
go run ./dev/examples/ddd-task -dsn ./ddd-task.db
```

输出：

```text
created task id=<uuid> version=1
renamed task id=<uuid> version=2
task id=<uuid> title="run production reference"
```

## 独立 Worker 模式

```bash
go run ./dev/examples/ddd-task -worker -dsn ./ddd-task.db -addr 127.0.0.1:9090
```

暴露：

```text
GET /healthz
GET /status
```

## 演示内容

```text
Task 版本化聚合
TaskCreated / TaskRenamed 事件
ApplyTaskCreated / ApplyTaskRenamed 回调
Repository.Save 事务写入聚合和事件流
SQLite EventStore / Checkpoints / Failures
Projection 幂等 upsert 读模型
Projector.RunOnce 异步投影
```

## 扩展点

生产应用可直接替换：

```text
SQLite -> MySQL / PostgreSQL / SQL Server
RunOnce -> projection.Runner 或 App.Options.Projectors
```

失败恢复：

```bash
go run ./cmd/projection-replay -driver sqlite -dsn ./ddd-task.db -projection task-view -list-failures
```

注意：该示例负责演示完整链路，不包含 HTTP 路由和业务鉴权。
