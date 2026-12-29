# Changelog

## v0.40.3 (2026-12-29)

### Security

- 升级 `golang.org/x/net` 至 v0.64.0，修复 GO-2026-7052；同步升级 `x/crypto`、`x/sys`、`x/sync`、`x/text`；
- CI 新增 `govulncheck` 漏洞扫描与 `gosec` 静态安全扫描。

### Fixed

- `WriteAny` 在反射解引用之前识别 `io.Reader` 与 `error`，保留指针接收者实现的类型（9c60b8b）。

### Changed

- CI 覆盖率门禁提升至总计 75%，`core`/`ddd`/`mvc`/`ops` 四组各 80%；
- 框架文档迁移至文档中心，README 仅保留入口与约束。

## v0.40.2 (2026-12-27)

### Fixed

- 删除 `route.go` 中 `!ok` 分支内不可达的 `err != nil` 判断；
- 稳定 Projection Worker 管理动作测试的超时与运行等待；
- 简化 ValidationError.Error 重复分支。

## v0.40.1 (2026-12-27)

### Changed

- MVC 代码按职责拆分：action、route、middleware、security、binding、errors、observability、context；
- 删除重复的绑定、错误处理和可观测性实现，复用统一 helper。

## v0.40.0 (2026-12-27)

### Added

- MVC 声明式路由、路径参数和 Action 目标；
- ActionSpec 方法/Content-Type 约束、Guards、Middleware；
- JSON/Form 增强绑定、嵌套结构、slice、time.Time、BindAndValidate；
- Security 扩展点：Session、Authenticate、CSRF、Authorize；
- Session-backed CSRF 保护；
- Action 级 Metrics、Trace、日志；
- HTML DefaultDir/DefaultTemplate 默认模板寻址与 Validate 启动校验；
- 结构化校验错误详情、统一 422 错误响应；
- MVC 并发测试、负载测试、JSON/HTML/Parallel Benchmark。

## v0.39.0 (2026-12-27)

### Added

- `ops/admin` 通用管理契约、组件/动作注册、统一 Handler 和可选独立 Server；
- 异步 operation 与 `OperationStore`；
- `AdminAuthorizer`/`Auditor` 通用抽象和 v1 HTTP API；
- Projection 适配异步 `rebuild`/`replay`/`clear_failures`、`DisableHTTP`；
- Outbox `replay_dead`、Retention `prune`、Notifier 只读适配器；
- 管理接口审计与操作状态测试。

### Changed

- Projection 管理鉴权/审计类型迁移到 `ops/admin` 并保留兼容别名；
- Projection Worker 审计接口改为 `Auditor.Record`。

## v0.38.0 (2026-12-26)

### Added

- Projection Worker 通用管理鉴权扩展点：`AdminAuthorizer`；
- Projection Worker 维护审计扩展点：`MaintenanceAuditor`、`MaintenanceEvent`；
- 管理鉴权错误语义：`ErrAdminUnauthorized`、`ErrAdminForbidden`。

## v0.37.0 (2026-12-26)

### Added

- `bootstrap.Options.Metrics`/`Tracer` 自动接入 Command/Query 中间件和 Projector 指标；
- README 增加管理后台状态/指标 API 接入示例。

## v0.36.0 (2026-12-26)

### Added

- 可挂载到管理后台的只读 Projection Handler：`projection.NewStatusHandler`；
- 团队 DDD/CQRS 开发规范文档：`21-DDD-CQRS团队开发规范.md`。

## v0.35.0 (2026-12-26)

### Added

- Worker `AutoReplay`/`AutoReplayDelay` 自动失败重放；
- MySQL/PostgreSQL/SQL Server 幂等存储集成测试；
- Worker 自动重放行为文档。

## v0.34.0 (2026-12-26)

### Added

- Worker `RebuildOnStart` 自动重建启动路径；
- `bootstrap.Stack.Rebuild` / `ReplayFailure` 便捷方法；
- Prometheus 告警规则与 Grafana Dashboard：`ops/observability`；
- Projection 压力测试、重启恢复、读故障注入测试；
- 多实例 lease 并发测试。

## v0.33.0 (2026-12-26)

### Added

- Projection 运维指标：lag、failures、checkpoint、latest position、running、healthy；
- `Projector.ReportMetrics` 和 Worker 可选 `/metrics` 暴露入口；
- 多实例 lease 并发测试。

## v0.32.0 (2026-12-26)

### Added

- Projection Worker 运维端点：`POST /rebuild`、`POST /replay`；
- `WorkerOptions`：管理令牌、HTTP 停机超时；
- Worker 维护期间安全停止/重启 Projector Runner 的测试。

## v0.31.0 (2026-12-26)

### Added

- CQRS 生产中间件：Command 幂等、事务、Metrics、Trace；Query Metrics/Trace；
- SQL 持久化幂等存储 `ddd/infrastructure/idempotency` 与四数据库迁移；
- bootstrap 支持 `CommandMiddleware` / `QueryMiddleware`；
- CQRS 中间件、事务回滚、持久化幂等测试。

## v0.30.0 (2026-12-26)

### Added

- 测试用内存 DB 驱动 `memory` 与 `liongo.NewMemoryDb`；
- 项目便捷装配 `ddd/bootstrap`：`NewMemoryStack`、`NewStack`、Repository/Projector/Command/Query/ReadModel Registry；
- CQRS 泛型辅助：`command.RegisterTyped`、`command.DispatchTyped`、`query.RegisterTyped`、`query.DispatchTyped`；
- 内存 DB 与 bootstrap 集成测试。

## v0.29.0 (2026-12-26)

### Changed

- 重组 `ddd` 包结构：
  - `ddd/domain/{model,event,repository,service}`；
  - `ddd/application/{service,command,query,dto,projection,readmodel,search}`；
  - `ddd/infrastructure/{repository,eventstore,projection,dao}`；
  - `ddd/interfaces/{response,dto,dispatch}`；
- Projection/Rebuilder 契约归 application，Projector/checkpoint/failure/worker 归 infrastructure；
- Repository 领域端口归 domain，具体 Repository 实现归 infrastructure；
- URL 用例派发适配器移到 interfaces/dispatch。

## v0.28.0 (2026-12-26)

### Added

- `dev/examples/ddd-task -worker` 独立 Worker 参考模式，演示 `projection.Worker` 的 `/healthz` 与 `/status`。

### Fixed

- MCP SSE 在发送响应头前先订阅通知，避免客户端刚连上时丢失服务端通知。

## v0.27.0 (2026-12-26)

### Added

- CQRS 骨架：`ddd/application/command`、`ddd/application/query` Dispatcher/Middleware；
- DTO 基础：`ddd/application/dto` 分页、ID、批量结果；
- 读侧 DAO：`ddd/infrastructure/dao.ReadDAO`；
- 读模型注册与一致性：`ddd/application/readmodel`；
- Projector 运维：`Status`、`Runner.Status`、`Worker`（`/healthz`、`/status`）、`Rebuild` 与 `Rebuilder`；
- `PositionStore`、`FailureStats`、`FailureClearer`、事务性 checkpoint 回退。

## v0.26.0 (2026-12-26)

### Added

- SQLite / SQL Server 事件流、checkpoint、failure 实现与迁移；
- `cmd/projection-replay -driver sqlite|sqlserver`；
- `projection.FailurePolicy`：`FailurePolicyContinue` 可记录死信后推进 checkpoint，要求配置 FailureStore；默认仍为停止；
- PostgreSQL/SQLite/SQL Server 事件管道集成测试；
- 完整 DDD 参考项目：`dev/examples/ddd-task`（Task 聚合、Repository、事件流、Projector、读模型、SQLite）。

## v0.25.0 (2026-12-26)

### Added

- PostgreSQL DDD 事件管道：`eventstore.Postgres`、`projection.PostgresCheckpoints`、`projection.PostgresFailures`；
- PostgreSQL 事件流/checkpoint/failure 迁移与集成测试；
- `cmd/projection-replay -driver postgres`。

## v0.24.0 (2026-12-26)

### Added

- `liongo.Options.Projectors` 与 `App.Run` 自动装配：HTTP Entry 与 Projection Runner 联合生命周期、相互取消。

### Fixed

- 稳定 MCP SSE 通知测试，避免覆盖率任务下 2 秒读取超时。

## v0.23.0 (2026-12-26)

### Added

- Projection 失败恢复：`CheckpointStore.Rewind`、`Projector.ReplayFailure`、`projection.ReplayFailure`、`cmd/projection-replay -replay-failure`；
- Projector 成功重放后自动清除对应 failure 记录；
- 事件 Schema 升级：`event.Upcaster`、`event.Upcast`、`projection.Options.Upcasters`。

## v0.22.0 (2026-12-26)

### Changed

- 移除旧同步事件发布栈：`core.Event/Publisher/Subscriber/Behavior`、`ddd/domain/event.Middleware`、`ddd/domain/model.Publisher/Subscriber`；
- `Entity` 改为 `RecordEvent`，事件只能通过 `Repository.Save` 进入事务性事件流/outbox；
- `Repository.Save` 使用版本化聚合 Insert/Update 语义，支持 `version` 乐观锁并使 `ById/Search` 恢复版本；
- 新增 `projection.Runner` 作为 Projector 组生命周期启动器。
- 新增本地 CI 工具：`docker-compose.ci.yml`、`ops/ci/ci-local.ps1`、`ops/ci/ci-local.sh`；支持 test/race/sqlserver/integration/all 和跳过 Docker/覆盖率。

## v0.21.0 (2026-12-26)

### Changed

- DDD 事件流/outbox/Projection/Projector 进入重建；冻结边界见 `doc-workspace/liongo/ADR/0001-ddd-event-stream-projection.md`；
- 旧 `event.Store/Stream`、`infra.Projector` 与反射式 Projection 标记为非生产接口，等待新实现替换。
- Phase 1：新增 `ddd/domain/event.Envelope/Record`、`ddd/infrastructure/eventstore.Store`、内存 Store 与 MySQL stream/outbox 实现；迁移位于 `ops/migrations/event`。
- Phase 2：新增 `ddd/infrastructure/projection`：Projection/Projector、checkpoint、MySQL checkpoint/lease、重试、批次消费与 Reset/rebuild 入口；迁移 `002_projection_checkpoints`。
- Phase 3：`Repository.Save(ctx, entity, projections...)` 接入事件流、同步投影、checkpoint 和 Entity 版本；移除旧反射式 `infra.Projection` 与 `Save(entity, projection)`。
- Phase 4：新增 Projection 失败记录/MySQL FailureStore、核心指标、`cmd/projection-replay` 运维命令和迁移 `003_projection_failures`；补充 `dev/examples/ddd-events` 与 MySQL Projector 端到端测试。
- 修复 `EntityBase.NewEntityId/InsEntityId` 未绑定 `EntityId` 的问题；修复 MySQL JSON 读取的测试断言。

## v0.20.0 (2026-12-22)

### Changed

- 版本线重置为 v0.20.0；模块路径恢复为 `github.com/darkerjoe/liongo`；
- 内部使用场景，不承诺 v1 API 稳定；
- `v8.0.6` 作为历史 `/v8` 版本保留。

### Fixed

- `Options.Fallback` / 命名 fallback 接入 App.Handler 与 API Entry；
- fallback 只在 RouteNotFound 时触发，405 保持 405；
- `RouteHandler` 保持纯 Route/Action 语义。
## v8.0.6 (2026-12-20)

### Added

- MCP Client 服务端通知回调（stdio + HTTP SSE）；
- OAuth JWT 支持 `issuer_jwks` 按 issuer 配置不同 JWKS；
- 相关测试。

## v8.0.5 (2026-12-20)

### Changed

- module path 迁移为 `github.com/darkerjoe/liongo/v8`；
- 全部 Go import 更新为 `/v8`；
- 所有示例、README 更新为新坐标；
- CI 增加 module path/tag 守卫与外部 module smoke test。

## v8.0.4 (2026-12-13)

### Changed

- MCP Server benchmark 改用 `b.Loop()`；
- 移除多余的 `b.ResetTimer()`。

## v8.0.3 (2026-12-13)

### Changed

- `mcp/client` 错误前缀统一为 `mcp client:`；
- 重写 `02` 路由派发与官方手册路由章节；
- 新增 MCP Server 基准；
- 新增真实 JWKS 环境变量集成测试。

## v8.0.2 (2026-12-13)

### Fixed

- README 快速开始改用 `RouteSpec` + `Action`，移除已删除的 `RouteTable`；
- OAuth API metadata 补齐 `ScopesSupported`；
- MCP Client `HTTPTransport.Timeout` 真正生效；
- 补 OAuth 重复注册测试。

## v8.0.1 (2026-12-12)

### Fixed

- MCP session 上限按创建顺序确定性淘汰，修复测试竞态。

## v8.0.0 (2026-12-12)

### Breaking

- 新增 `core.OAuth` 驱动契约与注册表；
- `core.Principal` 新增 `Scopes`；
- MCP OAuth 配置改为 driver，删除 `OAuthConfig.Verify`。

### Added

- `internal/oauth/static`；
- `internal/oauth/jwt`（JWKS 缓存/singleflight/软 TTL/kid 触发）；
- `internal/oauth/introspection`；
- `internal/oauth/resource`；
- API Entry 显式 OAuth 装配；
- OAuth 测试。

## v7.4.0 (2026-12-12)

### Added

- MCP Client HTTP 超时；
- 安全方法自动重试，`tools/call` 不重试；
- Session 上限确定性淘汰；
- Session 上限与重试测试；
- sampling/roots/elicitation 边界评估。

## v7.3.0 (2026-12-12)

### Added

- `dev/examples/mcp-http-server`；
- `dev/examples/mcp-http-client`；
- 实机验证 HTTP initialize/tools/list/tools/call。

## v7.2.4 (2026-12-12)

### Added

- OAuth 非法/过期 token 测试；
- 多客户端 SSE 广播测试。

## v7.2.3 (2026-12-12)

### Added

- 并发 `tools/call` 测试；
- SSE 通知端到端测试。

## v7.2.2 (2026-12-12)

### Added

- MCP HTTP Client ↔ Server 端到端测试；
- tools/call 超时测试；
- 覆盖率产物加入 `.gitignore`。

## v7.2.1 (2026-12-12)

### Fixed

- MCP HTTP session 增加 TTL 与上限，避免永久增长；
- `session_ttl` / `max_sessions` 配置。

## v7.2.0 (2026-12-12)

### Added

- MCP OAuth Resource Server 接入；
- Bearer token verifier；
- 401 `WWW-Authenticate` challenge；
- `/.well-known/oauth-protected-resource`；
- OAuth 测试。

## v7.1.0 (2026-12-12)

### Added

- `mcp/client.ListResources` / `ReadResource`；
- `mcp/client.ListPrompts` / `GetPrompt`；
- 客户端 resources/prompts 测试。

## v7.0.0 (2026-12-12)

### Breaking

- `core/mcp` 迁移到 `mcp`；
- `mcpclient` 迁移到 `mcp/client`；
- `internal/entry/mcp` 迁移到 `mcp/server`；
- `internal/mcp` 迁移到 `mcp/server/registry`。

## v6.2.0 (2026-12-12)

### Added

- 独立 `mcpclient` 包；
- HTTP transport；
- stdio transport；
- `initialize` / `tools/list` / `tools/call`；
- tools 自动翻页；
- stdio 集成测试。

## v6.1.2 (2026-12-12)

### Added

- MCP 服务端主动通知 `Server.Publish`；
- SSE 推送 `notifications/*/list_changed`；
- `App.MCPNotify` 与自动通知；
- `App.SetMCPNotifier`。

## v6.1.1 (2026-12-12)

### Added

- MCP tools/resources/prompts 分页 cursor；
- Tool `readOnlyHint` 注解；
- 分页测试。

## v6.1.0 (2026-12-12)

### Added

- MCP HTTP `Mcp-Session-Id` 生命周期；
- MCP `DELETE /mcp` 会话终止；
- SSE keepalive；
- `allowed_origins` / `auth` / `tool_timeout`；
- Tool 执行错误返回 `isError` result；
- initialize 协议版本读取。

## v6.0.0 (2026-12-12)

### Added

- `core/mcp` Tool/Resource/Prompt 公共契约；
- MCP Entry：stdio + Streamable HTTP；
- JSON-RPC initialize/tools/list/tools/call；
- JSON Schema 校验；
- `App.RegisterTool/RegisterResource/RegisterPrompt`；
- `dev/examples/mcp-server`。

## v5.0.2 (2026-12-12)

### Fixed

- 恢复 `TableInfo.HasUid`：uid 是 DDD 领域主键；
- 恢复 `TableInfo.ColumnLeng`：数据库列长度校验入口；
- 补充 TableInfo 测试。

## v5.0.1 (2026-12-12)

### Removed

- `type_table_info.go` 中重复的 MySQL 元数据 SQL；
- 无引用的 `TableInfo.HasUid` / `ColumnLeng`。

## v5.0.0 (2026-12-12)

### Breaking

- `dbkit.Capabilities` 删除未落地的 `Upsert`/`DeleteLimit`/`AdvisoryLock`；
- `internal/db.Mysql` 重命名为 `SQL`；
- `internal/db/builder.MysqlBuilder` 重命名为 `Builder`。

### Added

- 跨 MySQL/PostgreSQL/SQLite/SQL Server 的 Condition/Builder 生成测试。

## v4.0.1 (2026-12-12)

### Changed

- `LogHook` 合并进 `core/logger.go`；
- 删除 `core/log_hook.go`。

## v4.0.0 (2026-12-12)

### Breaking

- `TranslateFor` 并入 `core.Lang`；
- 删除 `core.LocaleTranslator`；
- 所有自定义 Lang 必须实现 `TranslateFor`。

## v3.1.11 (2026-12-12)

### Changed

- `core` 错误模型合并为 `error.go` + `error_test.go`；
- 删除 `errors.go`、`error_spec.go`、`error_message.go` 及对应测试分片。

## v3.1.10 (2026-12-12)

### Changed

- 全仓 382 个 Go 文件统一标准版权头；
- 补齐 175 个无头文件，统一 86 个旧版头。

## v3.1.9 (2026-12-11)

### Fixed

- 405 响应增加 `Allow` 头；
- `BindingKey` 对切片顺序不敏感；
- `AuthzGuard` 支持 TenantResolver/Selector；
- Route 500 安全化后记录原始错误；
- API Entry 与 App.RouteHandler 共用同一 HTTP pipeline；
- Route 协议索引保持 wildcard 优先级。

## v3.1.8 (2026-12-11)

### Fixed

- Route 500 错误信息泄漏；
- 协议索引 wildcard 优先级；
- 自定义 Route 未索引；
- RouteHandler/API Entry 的 MaxBodySize 413；
- 补充回归审查测试。

## v3.1.7 (2026-12-11)

### Added

- Route 协议索引；
- `BenchmarkRouteMatch100` 路由基准。

## v3.1.6 (2026-12-11)

### Added

- HTTP + SQLite + Authz + Route Guard 综合示例 `dev/examples/http-authz`；
- 示例验证 `GET /task/1 -> 200`。

## v3.1.5 (2026-12-11)

### Added

- Route `**` 多段通配符，匹配值放入 `Params["**"]`。

## v3.1.4 (2026-12-11)

### Added

- Route 级 `AuthzGuard`：Principal/Tenant/Decision 注入；
- MVC / DDD `ServeHTTP` 示例；
- `Core.ContextGuard`。

## v3.1.3 (2026-12-11)

### Fixed

- Route 未命中返回 404；
- target 命中但 method 不匹配返回 405；
- `Options.Bindings` 自动启用 API/CLI Route，并默认开启 MQ use_route。

## v3.1.2 (2026-12-11)

### Added

- 可运行 `dev/examples/grpc-entry`；
- 可运行 `dev/examples/mq-entry`。

### Fixed

- `RouteRequest.Payload` 贯通 CLI/gRPC/MQ Requester；
- MQ `Message.Payload` 不再丢失。

## v3.1.1 (2026-12-11)

### Added

- 真实 gRPC server/bufconn 端到端测试；
- 真实 MQ Consumer 回调 Route 的端到端测试。

## v3.1.0 (2026-12-11)

### Added

- 统一 `core.Binding`：Protocol / Operation / Target -> Action；
- `Options.Bindings`、`App.RegisterBinding(s)`；
- CLI / gRPC / MQ Binding 类型别名；
- API/CLI/gRPC/MQ 四入口 conformance 测试。

## v3.0.1 (2026-12-11)

### Fixed

- `App.Handler` 走完整 build 链（middleware + recover）；
- 补充 panic recovery / middleware 测试，覆盖率回到 60% 以上。

## v3.0.0 (2026-12-11)

### Changed

- BREAKING: 删除旧 HTTP 路由表、`Options.Table/Handlers/Targets`；
- BREAKING: 删除 `RouteTable/RouteArgs/Router` 公共 API；
- BREAKING: 删除 `mvc/ddd.Handler/HandlerFor`，改用 `Dispatch/DispatchFor/ServeHTTP`；
- BREAKING: 删除旧 routes.json 映射；
- 新增 Route-first 示例 `dev/examples/route-only`；
- 运维命令改用 `internal/ops`，不再依赖示例包。

## v2.5.0 (2026-12-11)

### Changed

- `Options.Fallbacks` 改为 `map[string]http.Handler`；
- 命名 fallback 不再依赖内部 HTTP Handler 类型。

## v2.4.0 (2026-12-11)

### Changed

- `Options.Fallback` 改为标准 `http.Handler`；
- MVC/DDD 直接作为 Fallback 使用；
- 删除公共 Fallback 对内部 HTTP Handler 类型的依赖。

## v2.3.1 (2026-12-11)

### Added

- `mvc.Dispatcher.ServeHTTP`；
- `ddd.Dispatcher.ServeHTTP`；
- MVC/DDD 可直接作为标准 `http.Handler` 使用。

## v2.3.0 (2026-12-11)

### Changed

- 删除门面 `liongo.Request/Response/Handler/RouteArgs/Router` 兼容别名；
- HTTP 类型只存在于 `internal/entry/api`；
- 新业务统一使用 `core.Invocation/Reply/Route`。

## v2.2.0 (2026-12-11)

### Added

- Route-first App：无需 `Options.Table`，仅用 Route/Action 启动；
- 空路由表 `BuildEmpty`；
- `Options.APIUseRoute` / `CLIUseRoute` 可独立启用。

## v2.1.0 (2026-12-11)

### Changed

- HTTP 契约再次下沉到 `internal/entry/api`，删除公共 `apientry`；
- 门面保留 `liongo.Request/Response/Handler/RouteArgs/Router` 别名；
- `core` 不再依赖 HTTP 契约。

## v2.0.0 (2026-12-11)

### Changed

- BREAKING: HTTP 契约从 `core` 移到 `apientry`；
- BREAKING: `core.Request/Response/Handler/Middleware/RouteArgs/Router` 删除；
- `apientry` 成为 HTTP/API 专用公共契约包；
- `core` 只保留 Entry / Dispatcher / Invocation / Reply / Route 等传输无关契约。

## v1.0.0 (2026-12-11)

### Added

- Entry / Dispatcher / Route / Invocation / Reply 公共 API 冻结；
- v1.0 兼容策略：`core.Request/Response` 保留 Deprecated，v2.0 删除。

## v1.0.0-rc.2 (2026-12-11)

### Added

- `LegacyRoute` / `LegacyHandlerAction` / `App.RegisterLegacyRoute`：旧 HTTP RouteArgs 接入 Route/Action；
- API UseRoute 支持 `api.handled` 旧 handler 直写响应；
- 旧 RouteOptions 的 Regex / Default / Append 迁移。

## v1.0.0-rc.1 (2026-12-11)

### Added

- v1.0 Entry / Dispatcher / Route 公共 API 冻结；
- API surface 编译期校验。

## v0.19.0 (2026-12-11)

### Added

- 审计保留调度器 `AuthzRetentionPolicy`；
- 启动即清理，之后按 Interval 周期执行；
- 管理 API 专用鉴权中间件 `AuthzAdminMiddleware`。

## v0.18.0 (2026-12-11)

### Added

- Route 优先级 `RoutePriority`；
- 注册时按优先级稳定排序；
- 同优先级精确绑定冲突检测。

## v0.17.0 (2026-12-11)

### Added

- `core.RouteRequest` / `Route` / `RouteMatch` / `Guard` / `Projector`；
- `core.RouteSpec` 与 `internal/route.Registry`；
- `App.RegisterRoute` / `MatchRoute` / `DispatchRoute`；
- `internal/entry/api.Requester`；
- `internal/entry/cli.Requester`（支持旧 `-url` 投影）；
- `internal/entry/api.Responder`（Reply -> HTTP）；
- `Options.APIUseRoute`：API Entry 可选走 Route -> Action；
- `Options.CLIUseRoute`：CLI Entry 可选走 Route -> Action；
- MQ `use_route` 模式；
- gRPC `DispatchRoute` Route helper。

## v0.16.1 (2026-12-11)

### Added

- 根目录布局守卫 `TestRootLayout`；
- `dev/README.md`、`ops/README.md`。

## v0.16.0 (2026-12-11)

### Changed

- 开发辅助集中到 `dev/`：`dev/bench`、`dev/examples`、`dev/scripts`；
- 部署资产集中到 `ops/migrations/`；
- `cmd/migrate` 默认目录改为 `ops/migrations`，保留旧路径回退。

## v0.15.1 (2026-12-11)

### Tests

- gRPC Entry health service 端到端测试；
- MQ Entry ack/retry 语义测试。

## v0.15.0 (2026-12-11)

### Added

- 官方 gRPC Entry shell：`internal/entry/grpc`；
- 官方 MQ Entry shell：`internal/entry/mq`；
- gRPC/MQ Entry 单元测试。

## v0.14.1 (2026-12-11)

### Added

- CLI Reply `cli.exit_code` 映射为 `core.ExitError`；
- CLI 命令接入 `DispatchAuthz`；
- 外部 Entry 示例 `dev/examples/entry-custom`。

## v0.14.0 (2026-12-10)

### Added

- `core.Entry` / `Dispatcher` / `Invocation` / `Reply` 公共契约；
- `internal/entry/api` 与 `internal/entry/cli` 内置 Entry；
- `app.Entry(name)`；
- `Options.Entries` 自定义 Entry 配置；
- 默认 Dispatcher + `RegisterAction`；
- `Options.Dispatcher` 自定义分发器；
- APIEntry 通过 Invocation/Dispatcher 进入 HTTP 链路；
- 新增 HTTP Invocation 分发测试；
- CLI Command Registry 与 `app.RegisterCommand`；
- `DispatchAuthz` 统一鉴权与 dispatch metrics；
- 外部 Entry 端到端测试；
- `core.Request` 标记 Deprecated（v1.0 移除）。

### Changed

- `runHTTP` / `runCLI` 删除，`Runner.Run` 委托 Entry；
- 默认入口保持 `api`。

## v0.13.1 (2026-12-10)

### Tests

- 新增连接池并发 Find 基准 `dev/bench/pool_bench_test.go`；
- 新增池尺寸 4/8/16 预热后基准 `dev/bench/pool_size_bench_test.go`。

## v0.13.0 (2026-12-10)

### Added

- 四库通用连接池配置：`max_open_conns`、`max_idle_conns`、`conn_max_lifetime_seconds`。

## v0.12.1 (2026-12-10)

### Fixed

- 批量 Insert 按数据库参数上限自动分块（SQLite 999、SQL Server 2100、MySQL/PG 65535）。

## v0.12.0 (2026-12-10)

### Tests

- 新增四库 CRUD/事务基准 `dev/bench/db_bench_test.go`（SQL Server 需显式 DSN）；
- 新增四库 authz Authorize 基准 `dev/bench/authz_bench_test.go`；
- 新增批量 Insert 与并发 Find 基准。

### Changed

- `Inserts` 改为单条多值 INSERT，批量写入不再逐条往返。

## v0.11.1 (2026-12-10)

### Fixed

- migrate `splitStatements` 支持 PostgreSQL dollar-quoted 函数体。

## v0.11.0 (2026-12-10)

### Added

- 公开 `dbkit` 方言 SDK：MySQL / PostgreSQL / SQLite / SQL Server；
- 占位符 rebind、标识符引用、能力矩阵；
- MySQL builder 接入 `dbkit.Dialect`，支持自定义方言引用；
- 元数据查询改为方言契约，MySQL/PostgreSQL/SQLite/SQL Server 查询已定义；
- 通用 `database/sql` 构造器 `NewSQL` 与驱动名/方言继承；
- 所有执行路径接入 `dbkit.Rebind`，支持 `$n` / `@pN` 占位符；
- `Insert` 返回 ID 策略：MySQL `LastInsertId`、PG/SQLite `RETURNING`、SQL Server `OUTPUT INSERTED`；
- 分页方言化：SQL Server `OFFSET/FETCH` 强制 `ORDER BY`；
- 新增 PostgreSQL `postgres`/`pgx` 驱动与 CRUD/ORM 集成测试（需 `LIONGO_POSTGRES_DSN`）；
- authz 支持 PostgreSQL 方言，含 schema/upsert/审计/保留；
- migrate 支持 PostgreSQL advisory lock、TIMESTAMPTZ 与占位符；
- 新增 SQLite `sqlite` 驱动（modernc.org/sqlite）与 CRUD/ORM/迁移/授权集成测试；
- 新增 SQL Server `sqlserver` 驱动、authz/migrate 方言与 CI container 集成测试。

## v0.10.1 (2026-12-10)

### Added

- 角色继承管理 API；
- Authz Grafana 面板；
- 权限更新/删除 API；
- 审计保留 `PruneAudit`；
- TenantAdmin/PlatformAdmin 鉴权示例；
- Casbin/OpenFGA/SpiceDB 扩展路线图。

## v0.10.0 (2026-12-09)

### Added

- `core.Authorizer` / `PolicyAdmin` / `ResourceLister` / `AuditSink` 契约；
- `internal/authz/mysql` 原生 RBAC + 资源 ACL 骨架；
- `internal/authz/tenant` 统一租户解析；
- `liongo.NewAuthorizer` / `liongo.NewTenantResolver` 门面；
- Session Principal 加载、HTTP 授权中间件、AccessScope/FieldSet 上下文与过滤助手；
- 字段策略 `fields_json` 与真实 MySQL 集成测试；
- `dev/examples/authz-task` DDD Service → Authorizer → AccessScope → Repository → FieldSet 示例；
- 权限管理 API 骨架与 `ops/migrations/authz/001_authz_init`；
- 角色分配 API、MySQL `AuditSink`、授权 metrics（decisions/duration/errors）；
- 角色更新/删除、审计查询 API、MySQL CI 集成覆盖；
- `dev/examples/authz-task/httpapi` HTTP 端到端示例；
- 权限失败关闭/安全验收测试与 benchmark；
- 权限更新/删除 API、审计保留 `PruneAudit`、TenantAdmin 示例、扩展路线图；
- 角色继承管理 API 与 Authz Grafana 面板。

## v0.9.0 (2026-12-09)

### Added

- FileSystem 操作耗时直方图 `liongo_filesystem_duration_seconds`；
- FileSystem duration collector；
- Grafana FileSystem 延迟面板；
- `ops/observability/RUNBOOK.md`。

## v0.8.1 (unreleased)

### Tests

- 扩展 public API 编译期签名冻结范围。

## v0.8.0 (2026-12-09)

### Added

- HTTP 指标改为 `liongo_http_request_duration_seconds`；
- HTTP 指标增加 `route` 模板标签与 `liongo_http_in_flight`；
- Prometheus 支持自定义直方图桶与抓取前 Collector；
- FileSystem / Cache 指标采集器；
- `ops/observability` Prometheus + Grafana 面板与告警。

## v0.7.1 (unreleased)

### Tests

- 增加 public API 编译期签名冻结测试。

## v0.7.0 (2026-12-08)

### Added

- `core.FileSystemStatsProvider` 可选接口；
- local / S3 / OSS 文件系统累计统计（操作、错误、读写字节）；
- S3/OSS 重试耗尽故障测试；
- 文件缓存与 S3/OSS 并发读取测试。

## v0.6.0 (2026-12-08)

### Added

- `cache.file` 新增 `max_items`，按 LRU 淘汰；
- 文件缓存 `TrySet` 已可观测写入错误；
- `liongo.UploadHandler` multipart 上传 handler；
- `liongo.FileHandler` 只读下载 handler；
- JPEG EXIF Orientation 自动旋转/镜像；
- 新增 image/file cache benchmark。

## v0.5.1 (2026-12-08)

### Changed

- 提升条件/文件系统/上传测试覆盖；
- local 文件系统增加基准；
- 覆盖率门禁恢复到 60%；
- OSS 真实端到端本轮跳过（无测试账号）。

### Fixed

- MinIO 集成测试分片大小符合 S3 5MB 限制；
- S3 canonical path、multipart、预签名 URL 已在真实 MinIO 验证；
- MySQL 测试夹具自动创建 `task` 表。

## v0.5.0 (2026-12-08)

### Added

- FileSystem：local、S3 兼容、OSS 原生驱动
- 文件上传、切片上传/断点续传、文件缓存、图片 Resize/Thumbnail
- `app.API()` / `app.CLI()` / `app.Request(name)` 入口
- 集中配置、插件/驱动注册

### Fixed

- 原生 multipart 完成后校验整文件 SHA-256
- 图片解码默认 50MP 上限
- CLI 驱动参数错误返回 error，不再 panic/os.Exit
- 请求体上限改为 App 级
- S3/OSS 普通 Put/Create 内存上限
- 文件系统错误判断统一

### Documentation

- 项目评估报告、改进实施文档
- FileSystem、S3/OSS、插件开发指南
