# MVC + DDD 示例

一个可直接运行的最小示例，演示：

```text
HTTP → MVC Controller → Application Service → 领域实体/事件 → 内存仓储
                              │
                              └─ DTO → JSON / HTML 视图
```

示例不依赖 MySQL，使用内存仓储，启动即可体验。

## 运行

```powershell
# 在仓库根目录
go run ./examples/mvc-ddd

# 或指定端口
go run ./examples/mvc-ddd -addr :9090
```

启动后：

| 地址 | 说明 |
| :--- | :--- |
| `http://127.0.0.1:8081/en/order/list` | HTML 列表（浏览器访问） |
| `http://127.0.0.1:8081/en/order/list.json` | JSON 列表 |
| `http://127.0.0.1:8081/en/order/detail/<id>` | HTML 详情 |
| `POST http://127.0.0.1:8081/en/order/create` | 创建订单（表单） |
| `http://127.0.0.1:8081/healthz` | 装配层健康检查 |

命令行验证：

```powershell
curl.exe http://127.0.0.1:8081/en/order/list.json

curl.exe -H "Accept: text/html" http://127.0.0.1:8081/en/order/list

curl.exe -X POST -d "name=鼠标&amount=99" `
  http://127.0.0.1:8081/en/order/create -i
```

创建成功会 302 跳转到详情页；`-i` 可看到 `Location`。

## 目录

```text
examples/mvc-ddd/
├── main.go          # 装配：Publisher + Service + Dispatcher + App
├── domain.go        # Order 聚合根、OrderPlaced 事件、日志订阅者
├── service.go       # 应用服务 + 内存仓储 + DTO
├── controller.go    # MVC 控制器：取参、调服务、选视图
└── views/           # HTML 模板（embed）
    ├── layout.html
    ├── order/list.html
    ├── order/detail.html
    └── error/404.html
```

## 关键点

**Controller 只做三件事**

```go
orders := c.Svc.List()
if view.WantsJSON(ctx.Request) {
    return orders, nil                        // API: 直接返回 DTO
}
return mvc.ViewData{Template: "order/list", Data: viewModel}, nil
```

**事务与领域规则在 Service**

```go
if amount <= 0 {
    return OrderDTO{}, core.ErrBadRequest("金额必须大于 0", nil)
}
order, err := NewOrder(name, amount, s.publisher)
```

创建订单会记录 `OrderPlaced` 事件，发布器匹配订阅者并打印：

```text
[event] OrderPlaced: 019a... 键盘 399
```

**错误映射由 Dispatcher 统一处理**

`core.ErrNotFound` → 404，HTML 渲染 `views/error/404.html`，JSON 输出统一错误结构。

## 说明

- 数据保存在内存，重启丢失；换成 MySQL 时只需替换 `OrderService` 的仓储实现。
- 内置模板函数演示了 `upper`、`money`（自定义）、`date`；完整函数表见官方手册第 15 章。
- 这是示例，不是生产模板；鉴权、日志、配置、迁移需按项目补充。
