// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/tenant/resolver.go
// +----------------------------------------------------------------------

package tenant

import (
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
)

// Resolver 解析请求租户；不信任未经验证的 Host/body 值。
type Resolver struct {
	AllowDomain bool
}

// Input 由 Session/域名/选择器组装；DomainTenant 必须由服务端映射验证。
type Input struct {
	Principal    core.Principal
	Selector     string
	DomainTenant string
}

// Resolve 返回本次请求唯一可信的 tenantID。
func (r Resolver) Resolve(input Input) (string, error) {
	principal := input.Principal
	if principal.SubjectID == "" {
		return "", fmt.Errorf("%w: subject is empty", core.ErrTenantRequired)
	}
	defaultTenant := principal.HomeTenantID
	if defaultTenant == "" && r.AllowDomain {
		defaultTenant = input.DomainTenant
	}
	selected := input.Selector
	if selected == "" {
		selected = defaultTenant
	}
	if selected == "" {
		return "", fmt.Errorf("%w: no default tenant", core.ErrTenantRequired)
	}
	if !allowed(principal, selected) {
		return "", fmt.Errorf("%w: tenant %s", core.ErrTenantForbidden, selected)
	}
	return selected, nil
}

func allowed(principal core.Principal, tenantID string) bool {
	for _, item := range principal.TenantIDs {
		if item == tenantID {
			return true
		}
	}
	return false
}
