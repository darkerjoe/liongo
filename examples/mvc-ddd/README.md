# MVC + DDD 示例（MySQL + ORM）

一个可直接运行的端到端示例，演示：

```text
HTTP → MVC Controller → Application Service → 领域实体/事件
                              │
                              ├─ Repository 端口
                              │      └─ infra: ORM(MySQL)
                              └─ DTO → JSON / HTML
```

示例使用真实 MySQL；启动时自动执行 `migrations/` 下的迁移建表，空表时插入两条示例数据。

## 准备数据库

任选一种方式提供连接信息：

```powershell
# 方式一：完整 DSN
$env:LIONGO_MYSQL_DSN = "user:pass@tcp(127.0.0.1:3306)/godevelop?charset=utf8mb4&parseTime=true&loc=Local"

# 方式二：分项
$env:LIONGO_MYSQL_USER = "root"
$env:LIONGO_MYSQL_PASSWORD = "***"
$env:LIONGO_MYSQL_HOST = "127.0.0.1"
$env:LIONGO_MYSQL_PORT = "3306"
$env:LIONGO_MYSQL_DATABASE = "godevelop"
```

启动时自动执行迁移：

```text
migrations/
├── 001_create_demo_orders.up.sql
└── 001_create_demo_orders.down.sql
```

迁移版本记录在 `schema_migrations`，空表时自动插入两条示例数据。

也可以用 CLI 查看/执行：

```powershell
go run ./cmd/migrate status -dir examples/mvc-ddd/migrations
go run ./cmd/migrate up -dir examples/mvc-ddd/migrations
```

## 运行

```powershell
go run ./examples/mvc-ddd

# 或显式指定
go run ./examples/mvc-ddd -addr :9090 -dsn "user:pass@tcp(127.0.0.1:3306)/godevelop?parseTime=true"
```

| 地址 | 说明 |
| :--- | :--- |
| `/en/order/list` | HTML 列表（分页 + 新建 + 删除） |
| `/en/order/list.json` | JSON 列表（含 total/page/pages） |
| `/en/order/detail/<id>` | HTML 详情 |
| `POST /en/order/create` | 创建订单 |
| `POST /en/order/delete/<id>` | 软删除订单 |
| `/healthz` | 健康检查 |

命令行验证：

```powershell
curl.exe http://127.0.0.1:8081/en/order/list.json

curl.exe -X POST -d "name=鼠标&amount=99" `
  http://127.0.0.1:8081/en/order/create -i

curl.exe -X POST http://127.0.0.1:8081/en/order/delete/<id> -i
```

## 目录

```text
examples/mvc-ddd/
├── main.go          # 装配：DB + Publisher + Service + Dispatcher + App
├── domain.go        # Order 聚合根、OrderPlaced 事件、日志订阅者
├── service.go       # 应用服务 + 仓储端口 + DTO/Page
├── infra.go         # ORM 持久化模型与仓储实现
├── migrations/      # 迁移 SQL（启动时自动执行）
├── controller.go    # MVC 控制器：取参、调服务、选视图
└── views/           # HTML 模板（embed）
```

## 分层要点

- `domain.go` 不依赖 ORM/HTTP，只表达实体与事件；
- `service.go` 定义仓储端口，返回 DTO，不关心存储；
- `infra.go` 用 `orm.Repository[orderRow]` 实现端口，负责映射；
- `controller.go` 只做传输适配、分页参数、视图选择；
- 删除使用 ORM 软删除，默认查询自动过滤 `deleted_at IS NULL`。

## 说明

- 示例表名 `demo_orders`，不会影响业务表；
- 金额、分页、软删除均由 ORM M4 提供；
- 领域事件 `OrderPlaced` 在创建时发布，订阅者打印到控制台；
- 这是示例，不是生产模板；鉴权、日志、配置、迁移需按项目补充。
