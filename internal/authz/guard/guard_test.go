package guard

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/core"
)

type fakeAuthorizer struct {
	allow bool
	err   error
}

func (f fakeAuthorizer) Authorize(context.Context, core.AuthzRequest) (core.Decision, error) {
	return core.Decision{Allow: f.allow}, f.err
}
func (f fakeAuthorizer) BatchAuthorize(context.Context, []core.AuthzRequest) ([]core.Decision, error) {
	return nil, nil
}

func routeMatch() core.RouteMatch {
	return core.RouteMatch{Route: &core.RouteSpec{RouteName: "task.read", ActionName: "task.read"}}
}

func TestGuardAllowAndInject(t *testing.T) {
	guard := New(Options{
		Authorizer: fakeAuthorizer{allow: true},
		Principal: func(context.Context, core.RouteRequest) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1"}, nil
		},
	})
	ctx, err := guard.CheckContext(context.Background(), core.RouteRequest{Target: "/task/1"}, routeMatch())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := core.PrincipalFrom(ctx); !ok {
		t.Fatal("principal not injected")
	}
	if tenant, ok := core.TenantFrom(ctx); !ok || tenant != "t1" {
		t.Fatalf("tenant=%q ok=%v", tenant, ok)
	}
}

func TestGuardDeny(t *testing.T) {
	guard := New(Options{
		Authorizer: fakeAuthorizer{allow: false},
		Principal: func(context.Context, core.RouteRequest) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", HomeTenantID: "t1"}, nil
		},
	})
	if _, err := guard.CheckContext(context.Background(), core.RouteRequest{}, routeMatch()); err == nil {
		t.Fatal("expected forbidden")
	}
}

func TestGuardAuthorizerError(t *testing.T) {
	guard := New(Options{
		Authorizer: fakeAuthorizer{err: errors.New("db")},
		Principal: func(context.Context, core.RouteRequest) (core.Principal, error) {
			return core.Principal{SubjectID: "u1", HomeTenantID: "t1"}, nil
		},
	})
	if _, err := guard.CheckContext(context.Background(), core.RouteRequest{}, routeMatch()); err == nil {
		t.Fatal("expected error")
	}
}
