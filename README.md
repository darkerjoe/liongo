# Liongo

Liongo 是一个以 `core` 契约为核心、`internal/**` 为驱动实现、`liongo` 为统一门面的 Go 应用框架。

> 当前状态：**v0.40.1 MVC 生产化整理版**。DDD 已按 domain/application/infrastructure/interfaces 分层；`bootstrap` 装配层、`memory` DB、CQRS 幂等/事务/Metrics/Trace 中间件可用；事件管道支持 MySQL、PostgreSQL、SQLite、SQL Server；生产部署前请阅读 `doc-workspace/liongo/07-风险与已知限制.md`。
>
> DDD 事件流、事务性 outbox、Projection/Projector 按 `doc-workspace/liongo/ADR/0001-ddd-event-stream-projection.md` 落地：Phase 1-4 已提供事件流、Projector、Repository.Save、失败记录和 `cmd/projection-replay`；MySQL/PostgreSQL/SQLite/SQL Server 事件管道已实现并有集成测试。
>
> 完整参考项目：`dev/examples/ddd-task`，演示 Task 聚合、Repository.Save、事件流、Projector、读模型和 SQLite 持久化。
>
> 团队开发规范：`doc-workspace/liongo/21-DDD-CQRS团队开发规范.md`。
>
> 旧同步 Publisher/Subscriber 已移除。事件发布路径统一为：`Entity.RecordEvent` 记录事件 → `Repository.Save` 在保存聚合的同一事务中写入事件流/outbox → `Projector`/`Projection` 消费；需要同步读模型时使用 `Repository.Save(ctx, entity, projection)`。

## 能力

- HTTP 应用装配、中间件、recover、访问日志、优雅退出
- Route -> Action 分发、Entry/Binding、缓存、协议索引
- 集中配置：`app.json`、`routes.json`、组件 JSON
- API / CLI / gRPC / MQ / MCP 入口：`app.API()`、`app.CLI()`、`app.Entry(name)`
- Cache、Cookie、DB、Lang、Logger、Session、Validate、Notifier、OAuth
- DDD、CQRS、DTO/DAO、MVC、ORM、Migrate
- FileSystem：local、S3 兼容、OSS 原生
- 文件上传、切片上传、文件缓存、图片 Resize/Thumbnail
- MCP Server / Client：stdio、Streamable HTTP、tools/resources/prompts

## 环境

- Go 1.26+
- MySQL 8.0.30+ / PostgreSQL 16+ / SQLite 3.35+ / SQL Server 2019+（启用 DB 时）
- Redis（启用 Redis Session/队列时）

## 快速测试：内存 DB

不启动真实数据库也可以测试 DDD/CQRS 骨架：

```go
db, err := liongo.NewMemoryDb(nil)
if err != nil {
    log.Fatal(err)
}
defer db.Close()
```

或直接装配完整的 DDD 测试栈：

```go
stack, err := bootstrap.NewMemoryStack(bootstrap.Options{
    RepositoryTable: "ddd_task",
    Schema: []string{`CREATE TABLE ddd_task (...)`},
    Projection:      taskView,
})
if err != nil {
    log.Fatal(err)
}
defer stack.Close()
```

`bootstrap.Stack` 会同时创建：

```text
Memory DB
EventStore
Checkpoints
Failures
Repository
Projector
Command/Query Dispatcher
ReadModel Registry
```

`memory` 是独立的内存驱动实例；`Close` 后销毁，适合单元测试和原型开发。真实数据库仍使用 `liongo.NewDb("mysql|postgres|sqlite|sqlserver", config)` 或 `bootstrap.NewStack(db, options)`。

## DDD 运维 API

指标接入：

```go
registry := liongo.NewMetricsRegistry()

stack, err := bootstrap.NewMemoryStack(bootstrap.Options{
    RepositoryTable: "ddd_task",
    Metrics:         registry,
    Projection:      taskView,
})
```

Worker 暴露管理端点：

```go
worker, err := projection.NewWorkerWithOptions(
    []*projection.Projector{stack.Projector},
    projection.WorkerOptions{
        Addr:           ":9090",
        AdminToken:     os.Getenv("LIONGO_ADMIN_TOKEN"),
        MetricsHandler: registry.Handler(),
    },
)
```

如果已有管理后台，只读挂载：

```go
handler := projection.NewStatusHandler(runner, registry.Handler())
mux.Handle("/ddd/", http.StripPrefix("/ddd", handler))
```

对应：

```text
GET /ddd/status
GET /ddd/healthz
GET /ddd/metrics
```

重建/重放等写操作继续使用 Worker：

```text
POST /rebuild
POST /replay
```

## MVC 生产化

MVC 现已支持：

```text
声明式路由与路径参数
Action 级方法/Content-Type 约束
Action 中间件与 Guard
JSON/Form 绑定、嵌套结构、slice、time.Time
BindAndValidate 与字段级 422 错误
Session/Authenticate/CSRF/Authorize 安全扩展点
Action 级 Metrics / Trace / 日志
HTML 模板 DefaultDir 默认寻址
HTML 模板启动校验
并发测试、Benchmark、压测
```

完整说明：

```text
doc-workspace/liongo/22-MVC生产化接入规范.md
```

## 通用管理接口 ops/admin

`v0.39.0` 新增统一管理契约：

```text
GET  /admin/v1/capabilities
GET  /admin/v1/health
GET  /admin/v1/status
GET  /admin/v1/operations/{id}
POST /admin/v1/components/{kind}/{name}/actions/{action}
```

动作异步执行，返回 `operation_id`；写动作必须显式注册。内置适配器：

```text
projection: rebuild / replay / clear_failures
outbox:     replay_dead
retention:  prune
notifier:   read-only stats
```

接入示例：

```go
registry := admin.NewRegistry()

worker, err := projection.NewWorkerWithOptions(projectors, projection.WorkerOptions{
    DisableHTTP: true,
})
if err != nil {
    return err
}
if err := worker.RegisterAdmin(registry); err != nil {
    return err
}

handler := registry.Handler(admin.HandlerOptions{
    Authorizer: authorizer,
    Auditor:    auditor,
    Metrics:    prometheusHandler,
})
```

管理接口可以选择同端口挂载，也可以独立端口：

```go
mux.Handle("/admin/", handler)

// 或
server := admin.NewServer(":9090", handler)
```

鉴权和审计不由 `ops/admin` 写死：

```go
type Authorizer interface {
    AuthorizeAdmin(ctx context.Context, r *http.Request) (admin.Identity, error)
}

type Auditor interface {
    Record(ctx context.Context, event admin.AuditEvent) error
}
```

LionIAM 适配器：

```text
lioniam/projectionadmin
  Authorizer -> OAuth Bearer + iam.admin + 平台管理员/租户权限
  Auditor    -> LionIAM audit_events
```

## 本地 CI

不必消耗 GitHub Actions 额度，可以直接在本地运行 CI 等价检查。

PowerShell（Windows）：

```powershell
.\ops\ci\ci-local.ps1 -Job test
.\ops\ci\ci-local.ps1 -Job race
.\ops\ci\ci-local.ps1 -Job sqlserver
.\ops\ci\ci-local.ps1 -Job integration
.\ops\ci\ci-local.ps1 -Job all
```

Bash（Linux/WSL/Git Bash）：

```bash
./ops/ci/ci-local.sh --job test
./ops/ci/ci-local.sh --job race
./ops/ci/ci-local.sh --job all
```

默认使用 `docker-compose.ci.yml` 启动以下服务：

```text
MySQL        127.0.0.1:13306
PostgreSQL   127.0.0.1:15432
SQL Server   127.0.0.1:11433
MinIO        127.0.0.1:19000
```

如果本机已经有对应服务，使用 `-SkipDocker` / `--skip-docker`，并提供环境变量：

```text
LIONGO_MYSQL_DSN
LIONGO_POSTGRES_DSN
LIONGO_SQLSERVER_DSN
LIONGO_S3_ENDPOINT / LIONGO_S3_BUCKET / LIONGO_S3_ACCESS_KEY / LIONGO_S3_SECRET_KEY
```

脚本还支持：

```text
-SkipCoverage / --skip-coverage   跳过覆盖率门禁
-KeepServices / --keep-services   执行后不停止容器
```

本地 Windows 环境如缺少 `covdata` 工具，建议在 WSL2/Linux 中运行覆盖率和 race 检查；Windows 原生可运行 test、vet、gofmt 和依赖检查。

## 快速开始

```go
package main

import (
    "context"
    "log"

    "github.com/darkerjoe/liongo"
    "github.com/darkerjoe/liongo/core"
)

func main() {
    app, err := liongo.New(liongo.Options{
        Addr:        ":8080",
        APIUseRoute: true,
    })
    if err != nil {
        log.Fatal(err)
    }
    defer app.Close()

    if err := app.RegisterAction("ping", func(context.Context, core.Invocation) (core.Reply, error) {
        return core.Reply{Data: map[string]any{"message": "pong"}}, nil
    }); err != nil {
        log.Fatal(err)
    }
    if err := app.RegisterRoute(&core.RouteSpec{
        RouteName:  "ping",
        ActionName: "ping",
        Protocols:  []string{"http"},
        Operations: []string{"GET"},
        Target:     "/ping",
    }); err != nil {
        log.Fatal(err)
    }
    if err := app.API().Run(context.Background()); err != nil {
        log.Fatal(err)
    }
}
```

## 配置初始化

```bash
go run ./cmd/liongo config:init
```

会生成 `configs/app.json`、`routes.json`、`filesystem.json` 等模板。

## 测试

```bash
go test ./...
go vet ./...
gofmt -l .
```

## 文档

框架文档位于独立仓库 `doc-workspace/liongo`，包括接口契约、配置契约、风险清单、FileSystem 设计与插件开发指南。

## License

MIT
