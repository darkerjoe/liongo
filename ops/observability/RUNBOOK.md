# Liongo Observability Runbook

## 1. `/metrics` 暴露

生产环境必须使用独立内网端口，不要直接暴露公网。

推荐：

```text
127.0.0.1:9091/metrics
```

或：

```text
监控网卡 IP:9091
```

通过以下方式保护：

- 安全组限制 Prometheus 来源；
- 反向代理 Basic Auth；
- 或 mTLS。

不要：

- 把 `/metrics` 挂到公网业务域名；
- 把 DSN、AccessKey、SecretKey 放进标签；
- 把对象 key、原始 URL、用户 ID 放进标签。

## 2. 抓取失败

检查：

```bash
curl -v http://127.0.0.1:9091/metrics
```

Prometheus Targets 页面：

```text
http://prometheus:9090/targets
```

常见原因：

- 端口未监听；
- 防火墙/安全组；
- target 配置错误；
- 应用未注册 `Registry.Handler()`。

## 3. 面板无数据

按顺序检查：

1. Prometheus 是否能抓到 target；
2. `liongo_http_requests_total` 是否有数据；
3. 是否启用了 `Metrics`；
4. 是否注册了 FileSystem/Cache collector；
5. dashboard 数据源是否指向正确 Prometheus。

## 4. 告警处置

### LiongoHTTP5xxHigh

1. 看 Overview 的 5xx 趋势；
2. 按 `route/status` 找 top 错误；
3. 查应用日志与 trace；
4. 回滚最近发布或降级依赖。

### LiongoHTTPP95Slow

1. 看 route 维度；
2. 区分数据库、对象存储、外部 HTTP；
3. 检查连接池/超时/重试；
4. 必要时限流。

### LiongoFileSystemErrors

1. 看 driver：local / s3 / oss；
2. 检查凭证、bucket、网络；
3. 检查磁盘空间/权限；
4. 检查重试是否耗尽。

### LiongoFileSystemSlow

1. 看 operation；
2. S3/OSS 检查网络与 region；
3. local 检查磁盘 IO；
4. 检查大文件/multipart。

### LiongoCacheHitRatioLow

1. 确认缓存是否被清空；
2. 检查 TTL 是否过短；
3. 检查 key 设计；
4. 检查缓存后端延迟。

### LiongoInstanceDown

1. 检查进程；
2. 检查端口；
3. 检查 Prometheus target；
4. 恢复后确认指标恢复。

## 5. 指标基数

禁止：

- `route` 使用原始 URL；
- `key`、`path`、`user_id`、`request_id` 作为标签；
- 高频动态值作为标签。

如果基数异常：

```promql
topk(10, count by (__name__)({__name__=~"liongo_.*"}))
```

## 6. 演示环境

```bash
cd ops/observability
docker compose up -d
```

- Prometheus: http://127.0.0.1:9090
- Grafana: http://127.0.0.1:3000

演示环境匿名 Admin，仅限本机，不可用于生产。
