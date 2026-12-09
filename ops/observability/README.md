# Liongo Observability Demo

本目录提供 Prometheus + Grafana 本地演示，以及 Liongo 面板/告警配置。

## 启动

```bash
cd ops/observability
docker compose up -d
```

- Prometheus: http://127.0.0.1:9090
- Grafana: http://127.0.0.1:3000
- Grafana 默认匿名 Admin，仅用于本机演示

## 抓取 Liongo

修改 `prometheus/prometheus.yml` 的 target：

```yaml
static_configs:
  - targets: ["liongo:8080"]
```

Liongo 需要通过独立内网端口暴露 `/metrics`，不要直接暴露公网。

示例：

```go
registry := liongo.NewMetricsRegistry()
registry.RegisterCollector(liongo.NewFileSystemCollector("local", fs))
registry.RegisterCollector(liongo.NewCacheCollector("file", cache))

mux := http.NewServeMux()
mux.Handle("/metrics", registry.Handler())
go http.ListenAndServe("127.0.0.1:9090", mux)
```

## 面板

- `liongo-overview.json`
- `liongo-filesystem.json`
- `liongo-cache.json`
- `liongo-outbox.json`
- `liongo-authz.json`

Grafana provisioning 会自动加载。

## 告警

`prometheus/alerts.yml` 包含：

- HTTP 5xx 比例
- HTTP P95/P99
- FileSystem 错误率
- Cache 命中率
- 实例 down

## Runbook

见 [`RUNBOOK.md`](RUNBOOK.md)。

## 注意

- `/metrics` 默认不内置鉴权；
- 生产必须使用内网端口、安全组、反向代理或 mTLS；
- 不要把 DSN、AccessKey、对象 key 作为标签；
- 面板 JSON 入库，避免手工漂移。
