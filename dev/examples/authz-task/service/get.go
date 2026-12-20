// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：dev/examples/authz-task/service/get.go
// +----------------------------------------------------------------------

package service

import (
	"context"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/domain"
	authzfield "github.com/darkerjoe/liongo/v8/internal/authz/field"
	authztenant "github.com/darkerjoe/liongo/v8/internal/authz/tenant"
)

type Get struct {
	authorizer core.Authorizer
	resolver   authztenant.Resolver
	repo       domain.Repository
}

func NewGet(authorizer core.Authorizer, resolver authztenant.Resolver, repo domain.Repository) *Get {
	return &Get{authorizer: authorizer, resolver: resolver, repo: repo}
}

// Execute 演示 DDD Service -> Authorizer -> Repository -> FieldSet 链路。
func (s *Get) Execute(ctx context.Context, principal core.Principal, selector, id string) (map[string]any, error) {
	if s.authorizer == nil || s.repo == nil {
		return nil, fmt.Errorf("%w: service is not configured", core.ErrAuthorizationUnavailable)
	}
	tenantID, err := s.resolver.Resolve(authztenant.Input{Principal: principal, Selector: selector})
	if err != nil {
		return nil, err
	}
	decision, err := s.authorizer.Authorize(ctx, core.AuthzRequest{
		Subject: core.Subject{
			ID: principal.SubjectID, Type: principal.SubjectType, TenantID: tenantID,
			PlatformAdmin: principal.PlatformAdmin, Attributes: principal.Attributes,
		},
		Resource: core.Resource{Type: "task", ID: id, TenantID: tenantID},
		Action:   "task:read",
	})
	if err != nil {
		return nil, err
	}
	if !decision.Allow {
		return nil, core.ErrAuthorizationDenied
	}
	task, err := s.repo.Find(ctx, decision.Scope, id)
	if err != nil {
		return nil, err
	}
	fields, err := authzfield.FromContext(core.WithDecision(ctx, decision))
	if err != nil {
		return nil, err
	}
	result := authzfield.FilterMap(fields, map[string]any{
		"id": task.ID, "title": task.Title, "secret": task.Secret,
	})
	return result, nil
}
