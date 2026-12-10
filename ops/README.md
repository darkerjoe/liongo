# ops

部署与运维资产。

```text
ops/
├── migrations/       # 数据库迁移
└── observability/    # Prometheus/Grafana
```

规则：

- 迁移 SQL 放 `ops/migrations/<domain>/<dialect>/`；
- 观测配置放 `ops/observability/`；
- 不在仓库根目录新增 `migrations/`。

`cmd/migrate` 默认目录为 `ops/migrations`；旧 `migrations/` 仅保留一个版本的回退。
