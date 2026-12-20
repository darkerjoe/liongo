// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/admin/middleware.go
// +----------------------------------------------------------------------

package admin

import (
	"net/http"

	"github.com/darkerjoe/liongo/v8/core"
)

// GuardOptions configures the admin API authorization middleware.
type GuardOptions struct {
	Authorizer core.Authorizer
	Principal  func(*http.Request) (core.Principal, error)
	Action     string
}

// Middleware protects authz admin endpoints with authorizer checks.
// Default action: authz:admin.
func Middleware(opts GuardOptions, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if opts.Authorizer == nil || opts.Principal == nil {
			http.Error(w, "authorization is not configured", http.StatusServiceUnavailable)
			return
		}
		principal, err := opts.Principal(r)
		if err != nil || principal.SubjectID == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if principal.HomeTenantID == "" {
			http.Error(w, "tenant required", http.StatusForbidden)
			return
		}
		action := opts.Action
		if action == "" {
			action = "authz:admin"
		}
		decision, err := opts.Authorizer.Authorize(r.Context(), core.AuthzRequest{
			Subject: core.Subject{
				ID: principal.SubjectID, Type: principal.SubjectType,
				TenantID: principal.HomeTenantID, PlatformAdmin: principal.PlatformAdmin,
				Attributes: principal.Attributes,
			},
			Resource: core.Resource{Type: "http", ID: r.URL.Path, TenantID: principal.HomeTenantID},
			Action:   action,
		})
		if err != nil {
			http.Error(w, "authorization unavailable", http.StatusServiceUnavailable)
			return
		}
		if !decision.Allow {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		ctx := core.WithPrincipal(r.Context(), principal)
		ctx = core.WithTenant(ctx, principal.HomeTenantID)
		ctx = core.WithDecision(ctx, decision)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
