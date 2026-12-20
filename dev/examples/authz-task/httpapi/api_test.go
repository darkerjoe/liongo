// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：api_test.go
// +----------------------------------------------------------------------

package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/domain"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/httpapi"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/service"
	authztenant "github.com/darkerjoe/liongo/v8/internal/authz/tenant"
)

type fakeRepo struct{}

func (fakeRepo) Find(ctx context.Context, scope core.AccessScope, id string) (*domain.Task, error) {
	if scope.TenantID != "t1" {
		return nil, core.ErrNotExist
	}
	return &domain.Task{ID: id, TenantID: "t1", Title: "Title", Secret: "Secret"}, nil
}

type fakeAuthorizer struct{}

func (fakeAuthorizer) Authorize(ctx context.Context, req core.AuthzRequest) (core.Decision, error) {
	tenantAdmin, _ := req.Subject.Attributes["tenant_admin"].(bool)
	if req.Subject.PlatformAdmin || req.Action == "task:read" || (req.Action == "authz:admin" && tenantAdmin) {
		return core.Decision{
			Allow: true, Scope: core.AccessScope{TenantID: req.Subject.TenantID},
			Fields: core.FieldSet{Read: []string{"title"}},
		}, nil
	}
	return core.Decision{Allow: false}, nil
}
func (fakeAuthorizer) BatchAuthorize(ctx context.Context, reqs []core.AuthzRequest) ([]core.Decision, error) {
	return nil, nil
}

func TestHTTPAuthorizationChain(t *testing.T) {
	repo := fakeRepo{}
	svc := service.NewGet(fakeAuthorizer{}, authztenant.Resolver{}, repo)
	handler := httpapi.New(httpapi.Options{
		Authorizer: fakeAuthorizer{},
		Resolver:   authztenant.Resolver{},
		Service:    svc,
		Admin: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		Principal: func(*http.Request) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1", TenantIDs: []string{"t1"}}, nil
		},
		Selector: func(r *http.Request) string { return r.Header.Get("X-Tenant-ID") },
	})

	request := httptest.NewRequest(http.MethodGet, "/tasks/task1", nil)
	request.Header.Set("X-Tenant-ID", "t1")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["title"] != "Title" {
		t.Fatalf("body=%+v", body)
	}
	if _, ok := body["secret"]; ok {
		t.Fatalf("secret leaked: %+v", body)
	}

	request = httptest.NewRequest(http.MethodGet, "/tasks/task1", nil)
	request.Header.Set("X-Tenant-ID", "t2")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("cross tenant status=%d", recorder.Code)
	}
}

func TestHTTPAdminRequiresPlatformAdmin(t *testing.T) {
	handler := httpapi.New(httpapi.Options{
		Authorizer: fakeAuthorizer{},
		Resolver:   authztenant.Resolver{},
		Admin: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		Principal: func(*http.Request) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1", TenantIDs: []string{"t1"}}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/admin/authz/roles", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d", recorder.Code)
	}
}

func TestHTTPTenantAdmin(t *testing.T) {
	handler := httpapi.New(httpapi.Options{
		Authorizer: fakeAuthorizer{},
		Resolver:   authztenant.Resolver{},
		Admin: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		Principal: func(*http.Request) (core.Principal, error) {
			return core.Principal{
				SubjectID: "u2", SubjectType: "user", HomeTenantID: "t1", TenantIDs: []string{"t1"},
				Attributes: map[string]any{"tenant_admin": true},
			}, nil
		},
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/authz/roles", nil))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status=%d", recorder.Code)
	}
}
