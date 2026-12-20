// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package guard adapts Authorizer to core.Guard.
// +----------------------------------------------------------------------

// Package guard adapts Authorizer to core.Guard.
package guard

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/authz/tenant"
)

// Options configures Route authorization.
type Options struct {
	Authorizer core.Authorizer
	Principal  func(context.Context, core.RouteRequest) (core.Principal, error)
	Resolver   tenant.Resolver
	Selector   func(core.RouteRequest) string
	Action     func(core.RouteRequest, core.RouteMatch) string
	Resource   func(core.RouteRequest, core.RouteMatch) core.Resource
}

// Guard authorizes a matched Route and injects authz context.
type Guard struct {
	opts Options
}

func New(opts Options) *Guard { return &Guard{opts: opts} }

func (g *Guard) Check(ctx context.Context, request core.RouteRequest, match core.RouteMatch) error {
	_, err := g.CheckContext(ctx, request, match)
	return err
}

func (g *Guard) CheckContext(ctx context.Context, request core.RouteRequest, match core.RouteMatch) (context.Context, error) {
	if g == nil || g.opts.Authorizer == nil {
		return ctx, errors.New("authz guard: authorizer is required")
	}
	principal, err := g.principal(ctx, request)
	if err != nil {
		return ctx, core.NewAppErrorSpec(core.ErrSpecUnauthorized)
	}
	tenantID := principal.HomeTenantID
	if g.opts.Resolver != (tenant.Resolver{}) || g.opts.Selector != nil {
		selector := ""
		if g.opts.Selector != nil {
			selector = g.opts.Selector(request)
		}
		resolved, err := g.opts.Resolver.Resolve(tenant.Input{
			Principal: principal, Selector: selector,
		})
		if err != nil {
			return ctx, core.NewAppErrorSpec(core.ErrSpecForbidden)
		}
		tenantID = resolved
	}
	if tenantID == "" {
		return ctx, core.NewAppErrorSpec(core.ErrSpecForbidden)
	}
	action := ""
	if g.opts.Action != nil {
		action = g.opts.Action(request, match)
	}
	if action == "" {
		action = match.Route.Action()
	}
	resource := core.Resource{Type: "route", ID: request.Target, TenantID: tenantID}
	if g.opts.Resource != nil {
		resource = g.opts.Resource(request, match)
		resource.TenantID = tenantID
	}
	decision, err := g.opts.Authorizer.Authorize(ctx, core.AuthzRequest{
		Subject: core.Subject{
			ID: principal.SubjectID, Type: principal.SubjectType,
			TenantID: tenantID, PlatformAdmin: principal.PlatformAdmin,
			Attributes: principal.Attributes,
		},
		Resource: resource,
		Action:   action,
	})
	if err != nil {
		return ctx, core.WrapAppErrorSpec(err, core.ErrSpecInternal)
	}
	if !decision.Allow {
		return ctx, core.NewAppErrorSpec(core.ErrSpecForbidden)
	}
	ctx = core.WithPrincipal(ctx, principal)
	ctx = core.WithTenant(ctx, tenantID)
	ctx = core.WithDecision(ctx, decision)
	return ctx, nil
}

func (g *Guard) principal(ctx context.Context, request core.RouteRequest) (core.Principal, error) {
	if g.opts.Principal != nil {
		return g.opts.Principal(ctx, request)
	}
	principal, ok := core.PrincipalFrom(ctx)
	if !ok {
		return core.Principal{}, errors.New("authz guard: principal missing")
	}
	return principal, nil
}
