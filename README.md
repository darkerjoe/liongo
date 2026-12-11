# Liongo

Liongo 是一个以 `core` 契约为核心、`internal/**` 为驱动实现、`liongo` 为统一门面的 Go 应用框架。

> 当前状态：**v3.0.1 Route-only 覆盖率修复版**。已接入 MySQL、PostgreSQL、SQLite、SQL Server 驱动；生产部署前请阅读 `doc-workspace/liongo/07-风险与已知限制.md`。

## 能力

- HTTP 应用装配、中间件、recover、访问日志、优雅退出
- 路由表、路由匹配、缓存、进程级路由树
- 集中配置：`app.json`、`routes.json`、组件 JSON
- API / CLI 入口：`app.API()`、`app.CLI()`、`app.Request(name)`
- Cache、Cookie、DB、Lang、Logger、Session、Validate、Notifier
- DDD、MVC、ORM、Migrate
- FileSystem：local、S3 兼容、OSS 原生
- 文件上传、切片上传、文件缓存、图片 Resize/Thumbnail

## 环境

- Go 1.26+
- MySQL 8.0.30+ / PostgreSQL 16+ / SQLite 3.35+ / SQL Server 2019+（启用 DB 时）
- Redis（启用 Redis Session/队列时）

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
    table := liongo.NewRouteTable()
    table.Route(core.RouteArgs{
        Pattern: "/ping",
        Method:  "GET",
        Handler: func(_ core.Request, res core.Response) {
            _ = res.SetCode(200).SetData("pong").Send()
        },
    })
    if err := table.Builder(); err != nil {
        log.Fatal(err)
    }

    app, err := liongo.New(liongo.Options{Addr: ":8080", Table: table})
    if err != nil {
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
