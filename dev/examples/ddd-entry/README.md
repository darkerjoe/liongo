# ddd-entry

DDD `ServeHTTP` 最小示例。

```bash
go run ./dev/examples/ddd-entry
curl http://127.0.0.1:8083/en/demo/ping
```

- `ddd.Dispatcher` 直接实现 `http.Handler`；
- 用例通过 `ddd.Registry` 注册；
- 不依赖旧 RouteTable/routes.json。
