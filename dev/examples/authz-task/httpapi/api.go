// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：dev/examples/authz-task/httpapi/api.go
// +----------------------------------------------------------------------

package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/service"
	authzmiddleware "github.com/darkerjoe/liongo/v8/internal/authz/middleware"
	authztenant "github.com/darkerjoe/liongo/v8/internal/authz/tenant"
)

// Options 是示例 HTTP 装配参数；Principal 必须由 Session/身份层提供。
type Options struct {
	Authorizer core.Authorizer
	Resolver   authztenant.Resolver
	Service    *service.Get
	Admin      http.Handler
	Principal  func(*http.Request) (core.Principal, error)
	Selector   func(*http.Request) string
}

// New 组装业务 API 与管理 API；两者都经过 AuthzMiddleware。
func New(opts Options) http.Handler {
	mux := http.NewServeMux()
	taskHandler := authzmiddleware.Handler(authzmiddleware.Options{
		Authorizer: opts.Authorizer,
		Loader:     opts.Principal,
		Resolver:   opts.Resolver,
		Selector:   opts.Selector,
		Action:     func(*http.Request) (string, error) { return "task:read", nil },
		Resource: func(r *http.Request) (core.Resource, error) {
			id := strings.TrimPrefix(r.URL.Path, "/tasks/")
			return core.Resource{Type: "task", ID: id}, nil
		},
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if opts.Service == nil {
			http.Error(w, "service is not configured", http.StatusServiceUnavailable)
			return
		}
		principal, ok := core.PrincipalFrom(r.Context())
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/tasks/")
		result, err := opts.Service.Execute(r.Context(), principal, r.Header.Get("X-Tenant-ID"), id)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(result)
	}))
	mux.Handle("/tasks/", taskHandler)

	adminHandler := authzmiddleware.Handler(authzmiddleware.Options{
		Authorizer: opts.Authorizer,
		Loader:     opts.Principal,
		Resolver:   opts.Resolver,
		Selector:   opts.Selector,
		Action:     func(*http.Request) (string, error) { return "authz:admin", nil },
		Resource:   func(r *http.Request) (core.Resource, error) { return core.Resource{Type: "http", ID: r.URL.Path}, nil },
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if opts.Admin == nil {
			http.Error(w, "admin is not configured", http.StatusServiceUnavailable)
			return
		}
		http.StripPrefix("/admin/authz", opts.Admin).ServeHTTP(w, r)
	}))
	mux.Handle("/admin/authz/", adminHandler)
	return mux
}
