# Authz Task Example

演示 Liongo 权限链路：

```text
Principal
  -> resolveTenant
  -> Authorizer.Authorize
  -> Decision.Scope / Decision.Fields
  -> Repository（强制 tenant scope）
  -> FieldSet 过滤
```

## 表

- `authz_demo_tasks`
- `authz_demo_roles`
- `authz_demo_permissions`
- `authz_demo_subject_roles`

## 运行

本示例的集成测试需要 MySQL：

```powershell
$env:LIONGO_AUTHZ_MYSQL_DSN='user:pass@tcp(127.0.0.1:3306)/db?charset=utf8mb4&parseTime=true&loc=UTC'
go test ./examples/authz-task/service -count=1 -v
```

未设置环境变量时自动 skip。

## HTTP 示例

```go
handler := httpapi.New(httpapi.Options{
    Authorizer: authorizer,
    Resolver:   authztenant.Resolver{},
    Service:    svc,
    Admin:      liongo.NewAuthzAdminHandler(authorizer),
    Principal:  loadPrincipalFromSession,
    Selector:   func(r *http.Request) string {
        return r.Header.Get("X-Tenant-ID")
    },
})
```

路由：

```text
GET /tasks/:id
GET /admin/authz/roles
GET /admin/authz/inheritance?tenant_id=t1
```

`Principal` 必须来自 Session/身份层；示例中的 `X-Tenant-ID` 只是已授权租户集合内的选择器。

管理 API 权限：

- PlatformAdmin：`Principal.PlatformAdmin=true`，仍经过 Authorizer 并写审计；
- TenantAdmin：给角色授予 `authz:admin` 权限，只能管理当前租户。

权限更新/删除：

```text
PUT    /admin/authz/permissions
DELETE /admin/authz/permissions?tenant_id=t1&id=1
```

审计保留：

```go
pruner, ok := authorizer.(liongo.AuditPruner)
if ok {
    _, _ = pruner.PruneAudit(ctx, time.Now().AddDate(0, -6, 0), 1000)
}
```

## 关键约束

- Repository 必须接收 `AccessScope`；
- 没有 tenant 的查询直接失败；
- 字段按 `FieldSet.Read` 过滤；
- 跨租户选择器被 `resolveTenant` 拒绝；
- 无角色/无 ACL 默认拒绝。
