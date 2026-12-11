// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：core/authz_context.go
// +----------------------------------------------------------------------

package core

import "context"

type authzContextKey int

const (
	authzPrincipalKey authzContextKey = iota
	authzTenantKey
	authzDecisionKey
)

// WithPrincipal 把已验证主体放入请求上下文。
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, authzPrincipalKey, principal)
}

// PrincipalFrom 读取主体；ok=false 表示未经过身份中间件。
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	value, ok := ctx.Value(authzPrincipalKey).(Principal)
	return value, ok
}

// WithTenant 把 resolveTenant 结果放入上下文。
func WithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, authzTenantKey, tenantID)
}

// TenantFrom 读取已解析租户。
func TenantFrom(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(authzTenantKey).(string)
	return value, ok
}

// WithDecision 把授权结果放入上下文。
func WithDecision(ctx context.Context, decision Decision) context.Context {
	return context.WithValue(ctx, authzDecisionKey, decision)
}

// DecisionFrom 读取授权结果；不存在时返回零值，调用方必须按拒绝处理。
func DecisionFrom(ctx context.Context) (Decision, bool) {
	value, ok := ctx.Value(authzDecisionKey).(Decision)
	return value, ok
}
