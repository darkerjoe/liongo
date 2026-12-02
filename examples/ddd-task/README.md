# ddd-task

DDD Phase 2 参考示例：只实现 `task/create` 全链路。

```text
/en/task/create
  → ddd.Dispatcher（URL 惯例 context/usecase）
  → service.Create
  → dto.CreateRequest.Parse/Validate
  → domain.Task + TaskWasCreated
  → infra.Repository（事务）
      → TaskProjection
      → orm.Repository.Create
  → event Publisher（TaskCreatedLogger）
  → code/message/data 信封
```

## 目录

```text
examples/ddd-task/
├── main.go
├── migrations/
├── task/
│   ├── domain/          # Task / TaskWasCreated / Repository 端口
│   ├── service/         # 用例服务 + dto
│   └── infra/           # ORM 行模型、仓储、投影、发布器
```

## 运行

```powershell
$env:LIONGO_MYSQL_DSN='root:password@tcp(127.0.0.1:3306)/godevelop?charset=utf8mb4&parseTime=true&loc=UTC'
go run ./examples/ddd-task -addr :8084
```

启动时执行 `ddd_task_migrations` 版本表下的迁移。

## 调用

```powershell
curl.exe -X POST -d "title=first task" http://127.0.0.1:8084/en/task/create
```

返回：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "01a...",
    "title": "first task",
    "status": "todo",
    "created_at": "2026-12-03T..."
  }
}
```

参数错误返回 `40000` / HTTP 400；未注册用例返回 `40400` / HTTP 404。

> 显式路由示例保留在 `main.go`，按框架约定匹配三段前缀后的 `/ping`，例如 `/en/system/health/ping`；`task/create` 走 DDD 惯例回退。
