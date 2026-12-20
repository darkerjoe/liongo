// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/scope/scope.go
// +----------------------------------------------------------------------

package scope

import (
	"context"
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
)

// FromContext 读取授权决策中的行级范围；缺失或拒绝时返回错误。
func FromContext(ctx context.Context) (core.AccessScope, error) {
	decision, ok := core.DecisionFrom(ctx)
	if !ok || !decision.Allow {
		return core.AccessScope{}, fmt.Errorf("%w: missing allow decision", core.ErrAuthorizationDenied)
	}
	if decision.Scope.TenantID == "" {
		return core.AccessScope{}, fmt.Errorf("%w: scope tenant is empty", core.ErrTenantRequired)
	}
	return decision.Scope, nil
}

// ApplyWhere 把 scope 合并到查询条件；已存在不同 tenant 时拒绝。
func ApplyWhere(scope core.AccessScope, where map[string]any) (map[string]any, error) {
	if scope.TenantID == "" {
		return nil, fmt.Errorf("%w: scope tenant is empty", core.ErrTenantRequired)
	}
	merged := make(map[string]any, len(where)+len(scope.RowFilter)+1)
	for key, value := range where {
		merged[key] = value
	}
	if existing, ok := merged["tenant_id"]; ok && fmt.Sprint(existing) != scope.TenantID {
		return nil, fmt.Errorf("%w: where tenant conflicts with scope", core.ErrTenantForbidden)
	}
	merged["tenant_id"] = scope.TenantID
	for key, value := range scope.RowFilter {
		if key == "tenant_id" {
			if fmt.Sprint(value) != scope.TenantID {
				return nil, fmt.Errorf("%w: row filter tenant conflicts", core.ErrTenantForbidden)
			}
			continue
		}
		merged[key] = value
	}
	return merged, nil
}

// RequireResource 校验资源 ID 是否在 scope 内；ResourceIDs 为空表示由 SQL 条件约束。
func RequireResource(scope core.AccessScope, resourceID string) error {
	if len(scope.ResourceIDs) == 0 {
		return nil
	}
	for _, id := range scope.ResourceIDs {
		if id == resourceID {
			return nil
		}
	}
	return errors.New("authz scope: resource not allowed")
}
