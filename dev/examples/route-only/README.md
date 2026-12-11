# route-only

最小 Route-first 应用。

```bash
go run ./dev/examples/route-only
curl http://127.0.0.1:8080/ping
```

没有 `RouteTable`、`routes.json` 或旧 HTTP handler。

```go
app, _ := liongo.New(liongo.Options{APIUseRoute: true, CLIUseRoute: true})
app.RegisterAction("ping", handler)
app.RegisterRoute(&core.RouteSpec{
    RouteName: "ping", ActionName: "ping",
    Protocols: []string{"http"}, Operations: []string{"GET"}, Target: "/ping",
})
```
