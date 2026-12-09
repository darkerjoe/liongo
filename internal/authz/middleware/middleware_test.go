package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/authz/tenant"
)

type allowAuthorizer struct{}

func (allowAuthorizer) Authorize(context.Context, core.AuthzRequest) (core.Decision, error) {
	return core.Decision{Allow: true, Scope: core.AccessScope{TenantID: "t1"}, Reason: "test"}, nil
}
func (allowAuthorizer) BatchAuthorize(context.Context, []core.AuthzRequest) ([]core.Decision, error) {
	return nil, nil
}

func TestHandlerInjectsContext(t *testing.T) {
	Handler(Options{
		Authorizer: allowAuthorizer{},
		Loader: func(*http.Request) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1", TenantIDs: []string{"t1"}}, nil
		},
		Resolver: tenant.Resolver{},
		Action:   func(*http.Request) (string, error) { return "article:read", nil },
		Resource: func(*http.Request) (core.Resource, error) {
			return core.Resource{Type: "article", ID: "1"}, nil
		},
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := core.PrincipalFrom(r.Context())
		if !ok || principal.SubjectID != "u1" {
			t.Fatal("principal missing")
		}
		if tenantID, ok := core.TenantFrom(r.Context()); !ok || tenantID != "t1" {
			t.Fatal("tenant missing")
		}
		if decision, ok := core.DecisionFrom(r.Context()); !ok || !decision.Allow {
			t.Fatal("decision missing")
		}
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/articles/1", nil))
}

func TestHandlerDeniesCrossTenant(t *testing.T) {
	handler := Handler(Options{
		Authorizer: allowAuthorizer{},
		Loader: func(*http.Request) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", HomeTenantID: "t1", TenantIDs: []string{"t1"}}, nil
		},
		Resolver: tenant.Resolver{},
		Selector: func(*http.Request) string { return "t2" },
		Action:   func(*http.Request) (string, error) { return "article:read", nil },
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not run")
	}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d", recorder.Code)
	}
}
