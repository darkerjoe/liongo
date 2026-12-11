# mvc-entry

MVC `ServeHTTP` 最小示例。

```bash
go run ./dev/examples/mvc-entry
curl http://127.0.0.1:8082/en/demo/ping
```

- `mvc.Dispatcher` 直接实现 `http.Handler`；
- 不依赖旧 RouteTable/routes.json。
