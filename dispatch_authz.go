// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：dispatch_authz.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
)

var (
	// ErrDispatchForbidden 表示 Dispatcher 鉴权拒绝。
	ErrDispatchForbidden = errors.New("liongo: dispatch forbidden")
	// ErrDispatchUnauthorized 表示 Dispatcher 缺少主体。
	ErrDispatchUnauthorized = errors.New("liongo: dispatch unauthorized")
)

// DispatchAuthz 配置传输无关的 Dispatcher 鉴权。
// 仅用于自定义 Entry；HTTP 入口仍由 AuthzMiddleware 负责。
type DispatchAuthz struct {
	Authorizer core.Authorizer
	Principal  func(ctx context.Context, invocation core.Invocation) (core.Principal, error)
	Action     func(invocation core.Invocation) (string, error)
	Resource   func(invocation core.Invocation) (core.Resource, error)
}

func (a *App) authorizeInvocation(ctx context.Context, invocation core.Invocation) (context.Context, core.Invocation, error) {
	config := a.opts.DispatchAuthz
	if config == nil {
		return ctx, invocation, nil
	}
	if config.Authorizer == nil || config.Principal == nil {
		return ctx, invocation, fmt.Errorf("%w: authorizer/principal required", core.ErrAuthorizationUnavailable)
	}
	principal, err := config.Principal(ctx, invocation)
	if err != nil || principal.SubjectID == "" {
		return ctx, invocation, ErrDispatchUnauthorized
	}
	tenantID := principal.HomeTenantID
	if tenantID == "" {
		return ctx, invocation, fmt.Errorf("%w: tenant required", core.ErrTenantRequired)
	}
	action := invocation.Action
	if config.Action != nil {
		action, err = config.Action(invocation)
		if err != nil {
			return ctx, invocation, fmt.Errorf("%w: action: %v", core.ErrPolicyInvalid, err)
		}
	}
	if action == "" {
		return ctx, invocation, fmt.Errorf("%w: action required", core.ErrPolicyInvalid)
	}
	resource := core.Resource{Type: invocation.Entry, ID: invocation.Resource}
	if config.Resource != nil {
		resource, err = config.Resource(invocation)
		if err != nil {
			return ctx, invocation, fmt.Errorf("%w: resource: %v", core.ErrPolicyInvalid, err)
		}
	}
	resource.TenantID = tenantID
	decision, err := config.Authorizer.Authorize(ctx, core.AuthzRequest{
		Subject: core.Subject{
			ID: principal.SubjectID, Type: principal.SubjectType, TenantID: tenantID,
			PlatformAdmin: principal.PlatformAdmin, Attributes: principal.Attributes,
		},
		Resource: resource,
		Action:   action,
	})
	if err != nil {
		return ctx, invocation, fmt.Errorf("%w: %v", core.ErrAuthorizationUnavailable, err)
	}
	if !decision.Allow {
		return ctx, invocation, ErrDispatchForbidden
	}
	ctx = core.WithPrincipal(ctx, principal)
	ctx = core.WithTenant(ctx, tenantID)
	ctx = core.WithDecision(ctx, decision)
	return ctx, invocation, nil
}
