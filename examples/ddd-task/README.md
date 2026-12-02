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

删除（当前为物理删除）：

```powershell
curl.exe -X POST http://127.0.0.1:8084/en/task/delete/<id>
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

PATCH（按顺序执行，支持 create/update/delete）：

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
    "updated_at": "2026-12-03T..."
  }
}
```

参数错误返回 `40000` / HTTP 400；未找到 `40400` / HTTP 404。

## 说明

- `search` 的字段/操作符/类型由 `search.Schema` 白名单控制；
- `search` 的 `fields` 会校验，但当前仓储固定返回完整行；
- `delete` 当前为物理删除，删除后触发 `TaskWasDeleted`；
- 显式路由示例保留在 `main.go`，按框架约定匹配三段前缀后的 `/ping`，例如 `/en/system/health/ping`。
