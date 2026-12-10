# dev

开发辅助区，不进入生产构建。

```text
dev/
├── bench/       # 基准
├── examples/    # 示例
└── scripts/     # 开发脚本
```

规则：

- 新基准放 `dev/bench/`；
- 新示例放 `dev/examples/`；
- 新脚本放 `dev/scripts/`；
- 不在仓库根目录新增 `bench/`、`examples/`、`scripts/`。

运行：

```powershell
go test ./dev/bench -run '^$' -bench .
powershell -ExecutionPolicy Bypass -File .\dev\scripts\check.ps1
```
