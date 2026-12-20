// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/middleware/middleware.go
// +----------------------------------------------------------------------

package middleware

import (
	"errors"
	"net/http"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/authz/tenant"
)

// Options 描述 Principal、租户、动作和资源的提取方式。
type Options struct {
	Authorizer   core.Authorizer
	Loader       func(*http.Request) (core.Principal, error)
	Resolver     tenant.Resolver
	Selector     func(*http.Request) string
	DomainTenant func(*http.Request) string
	Action       func(*http.Request) (string, error)
	Resource     func(*http.Request) (core.Resource, error)
}

// Handler 执行 resolveTenant -> Authorize -> 注入上下文。
func Handler(opts Options, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if opts.Authorizer == nil || opts.Loader == nil {
			http.Error(w, "authorization is not configured", http.StatusServiceUnavailable)
			return
		}
		principal, err := opts.Loader(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		selector, domainTenant := "", ""
		if opts.Selector != nil {
			selector = opts.Selector(r)
		}
		if opts.DomainTenant != nil {
			domainTenant = opts.DomainTenant(r)
		}
		tenantID, err := opts.Resolver.Resolve(tenant.Input{
			Principal: principal, Selector: selector, DomainTenant: domainTenant,
		})
		if err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		action := ""
		if opts.Action != nil {
			action, err = opts.Action(r)
			if err != nil {
				http.Error(w, "invalid action", http.StatusBadRequest)
				return
			}
		}
		if action == "" {
			http.Error(w, "authorization action is required", http.StatusInternalServerError)
			return
		}
		resource := core.Resource{Type: "http", ID: r.URL.Path}
		if opts.Resource != nil {
			resource, err = opts.Resource(r)
			if err != nil {
				http.Error(w, "invalid resource", http.StatusBadRequest)
				return
			}
		}
		resource.TenantID = tenantID
		request := core.AuthzRequest{
			Subject: core.Subject{
				ID: principal.SubjectID, Type: principal.SubjectType,
				TenantID: tenantID, PlatformAdmin: principal.PlatformAdmin,
				Attributes: principal.Attributes,
			},
			Resource: resource,
			Action:   action,
		}
		decision, err := opts.Authorizer.Authorize(r.Context(), request)
		if err != nil {
			http.Error(w, "authorization unavailable", http.StatusServiceUnavailable)
			return
		}
		if !decision.Allow {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		ctx := core.WithPrincipal(r.Context(), principal)
		ctx = core.WithTenant(ctx, tenantID)
		ctx = core.WithDecision(ctx, decision)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Decision 读取中间件注入的决策。
func Decision(r *http.Request) (core.Decision, error) {
	if r == nil {
		return core.Decision{}, errors.New("authz middleware: nil request")
	}
	decision, ok := core.DecisionFrom(r.Context())
	if !ok {
		return core.Decision{}, errors.New("authz middleware: decision missing")
	}
	return decision, nil
}
