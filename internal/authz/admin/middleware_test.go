// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：middleware_test.go
// +----------------------------------------------------------------------

package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type fakeAuthorizer struct{ allow bool }

func (f fakeAuthorizer) Authorize(context.Context, core.AuthzRequest) (core.Decision, error) {
	return core.Decision{Allow: f.allow}, nil
}
func (f fakeAuthorizer) BatchAuthorize(context.Context, []core.AuthzRequest) ([]core.Decision, error) {
	return nil, nil
}

func TestMiddleware(t *testing.T) {
	handler := Middleware(GuardOptions{
		Authorizer: fakeAuthorizer{allow: true},
		Principal: func(*http.Request) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1"}, nil
		},
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := core.PrincipalFrom(r.Context()); !ok {
			t.Fatal("principal missing")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/authz/roles", nil))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status=%d", recorder.Code)
	}
}

func TestMiddlewareDenies(t *testing.T) {
	handler := Middleware(GuardOptions{
		Authorizer: fakeAuthorizer{allow: false},
		Principal: func(*http.Request) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1"}, nil
		},
	}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler must not run")
	}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/authz/roles", nil))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d", recorder.Code)
	}
}
