# Liongo Observability

该目录提供 DDD/CQRS 的 Prometheus 告警规则和 Grafana Dashboard 示例。

## 使用

1. 将 `liongo_command_total`、`liongo_query_total`、`liongo_projection_*` 指标接入 `/metrics`。
2. 将 `alerts.yml` 放入 Prometheus rule_files。
3. 导入 `grafana-dashboard.json`。

## 告警规则

```text
LiongoProjectionUnhealthy    Projection 失败或最近错误
LiongoProjectionFailures     存在未处理失败事件
LiongoProjectionLagHigh      lag 超过 1000
LiongoProjectionWorkerDown   Worker target down
LiongoCommandErrorRate       Command error rate > 5%
LiongoQueryErrorRate         Query error rate > 5%
```

阈值是示例，应按业务延迟和吞吐调整。

## 指标

```text
liongo_projection_checkpoint_position
liongo_projection_latest_position
liongo_projection_lag
liongo_projection_failures
liongo_projection_running
liongo_projection_healthy
liongo_command_total
liongo_command_duration_seconds
liongo_query_total
liongo_query_duration_seconds
```
