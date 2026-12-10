# ddd-task

DDD Phase 2/3 参考示例：`create` / `update` / `delete` / `search` / `patch` 全链路。

```text
/en/task/{create|update|delete|search|patch}
  → ddd.Dispatcher（URL 惯例 context/usecase）
  → service.<UseCase>
  → dto.<Request>.Parse/Validate
  → domain.Task + TaskWasCreated/Updated/Deleted
  → infra.Repository（事务）
      → TaskProjection
      → orm.Create/Update/Delete/Select
  → event Publisher（TaskCreatedLogger）
  → code/message/data 信封
```

## 目录

```text
examples/ddd-task/
├── main.go
├── migrations/
├── task/
│   ├── domain/          # Task / 事件 / Repository 端口
│   ├── service/         # create/update/delete/search/patch + dto
│   └── infra/           # ORM 行模型、仓储、投影、发布器
```

## 运行

```powershell
$env:LIONGO_MYSQL_DSN='root:password@tcp(127.0.0.1:3306)/godevelop?charset=utf8mb4&parseTime=true&loc=UTC'
go run ./examples/ddd-task -addr :8084
```

启动时执行 `ddd_task_migrations` 版本表下的迁移。

## 调用

创建：

```powershell
curl.exe -X POST -d "title=first task" http://127.0.0.1:8084/en/task/create
```

更新（支持只传 title 或 status）：

```powershell
curl.exe -X POST -d "status=done" http://127.0.0.1:8084/en/task/update/<id>
```

删除（软删除，`deleted_at` 置位；查询自动过滤）：

```powershell
curl.exe -X POST http://127.0.0.1:8084/en/task/delete/<id>
```

恢复：

```powershell
curl.exe -X POST http://127.0.0.1:8084/en/task/restore/<id>
```

搜索（JSON body）：

```powershell
$body = @'
{
  "where": [
    {"field": "status", "op": "eq", "value": "done"},
    {"field": "created_at", "op": "between", "from": "2026-12-03", "to": "2026-12-04"}
  ],
  "order": [{"field": "created_at", "direction": "desc"}],
  "page": 1,
  "size": 10
}
'@
$body | curl.exe -X POST -H "Content-Type: application/json" --data-binary "@-" http://127.0.0.1:8084/en/task/search
```

PATCH（整体事务，按顺序执行 create/update/delete；任一操作失败全部回滚）：

```powershell
$body = @'
{
  "patch": [
    {"op": "update", "params": {"id": "<id>", "title": "patched"}},
    {"op": "delete", "params": {"id": "<id>"}}
  ]
}
'@
$body | curl.exe -X PATCH -H "Content-Type: application/json" --data-binary "@-" http://127.0.0.1:8084/en/task/patch
```

成功返回：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "01a...",
    "title": "first task",
    "status": "todo",
    "created_at": "2026-12-03T...",
    "updated_at": "2026-12-03T...",
    "version": 0
  }
}
```

参数错误返回 `40000` / HTTP 400；未找到 `40400` / HTTP 404；并发更新冲突返回 `40900` / HTTP 409。

## 说明

- `search` 的字段/操作符/类型由 `search.Schema` 白名单控制；
- `search` 从 `ddd_task_views` 读模型查询，支持 `fields` 字段投影与多列 `order`；
- `update` 使用 `version` 乐观锁，冲突返回 40900；
- `delete` 为软删除，同时移除读模型行；
- `patch` 在同一个事务内执行；
- 领域事件与业务数据同事务写入 `ddd_event_outbox`，后台 relay 每 2 秒投递；
- relay 使用 `locked_by/locked_until` 租约领取，多实例安全；失败按 `attempts` 退避，超过 5 次进入 `ddd_event_outbox_dead`；
- 消费者用 `ddd_consumer_events (consumer,event_id)` 去重，重复投递不会重复执行；
- 显式路由示例保留在 `main.go`，按框架约定匹配三段前缀后的 `/ping`，例如 `/en/system/health/ping`。

## Outbox 运维

运维端点受 `-ops-token` 保护；未配置 token 时只允许本机回环地址访问：

```powershell
go run ./examples/ddd-task -ops-token secret
curl.exe -H "X-Ops-Token: secret" http://127.0.0.1:8084/en/system/health/outbox
curl.exe -H "X-Ops-Token: secret" http://127.0.0.1:8084/en/system/health/metrics
```

指标接口：

```powershell
curl.exe http://127.0.0.1:8084/en/system/health/outbox
```

返回：

```json
{"pending":0,"locked":0,"dead":0,"oldest_age_seconds":0}
```

Prometheus 文本指标（`/en/system/health/metrics`）：

```text
liongo_outbox_pending 0
liongo_outbox_locked 0
liongo_outbox_dead 0
liongo_outbox_oldest_age_seconds 0
liongo_http_request_total{method="GET",status="200"} 1
liongo_db_open_connections 2
```

包含框架 HTTP 指标与数据库连接池指标；告警规则见 `ops/alerts.yml`。

消费幂等记录清理：

```powershell
go run ./cmd/consumer-gc -yes -days 30 `
  -dsn 'root:password@tcp(127.0.0.1:3306)/godevelop?charset=utf8mb4&parseTime=true&loc=UTC'
```

死信重放：

```powershell
go run ./cmd/outbox-replay -all -yes `
  -dsn 'root:password@tcp(127.0.0.1:3306)/godevelop?charset=utf8mb4&parseTime=true&loc=UTC'
```

重放会把死信行重新写回 outbox（`attempts=0`、`last_error=NULL`），由 relay 再次投递。

## 投影重建

读模型损坏或需要全量回填时：

```powershell
go run ./cmd/task-rebuild -yes `
  -dsn 'root:password@tcp(127.0.0.1:3306)/godevelop?charset=utf8mb4&parseTime=true&loc=UTC'
```

命令在事务内清空 `ddd_task_views`，再从 `ddd_tasks` 的未删除行重建。
