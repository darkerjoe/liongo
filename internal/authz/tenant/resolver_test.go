// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：resolver_test.go
// +----------------------------------------------------------------------

package tenant

import (
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestResolverUsesHomeTenant(t *testing.T) {
	resolver := Resolver{}
	tenantID, err := resolver.Resolve(Input{Principal: core.Principal{
		SubjectID: "u1", HomeTenantID: "t1", TenantIDs: []string{"t1"},
	}})
	if err != nil || tenantID != "t1" {
		t.Fatalf("tenant=%q err=%v", tenantID, err)
	}
}

func TestResolverSelectorMustBeAllowed(t *testing.T) {
	resolver := Resolver{}
	principal := core.Principal{SubjectID: "u1", HomeTenantID: "t1", TenantIDs: []string{"t1", "t2"}}
	if tenantID, err := resolver.Resolve(Input{Principal: principal, Selector: "t2"}); err != nil || tenantID != "t2" {
		t.Fatalf("tenant=%q err=%v", tenantID, err)
	}
	if _, err := resolver.Resolve(Input{Principal: principal, Selector: "t3"}); !errors.Is(err, core.ErrTenantForbidden) {
		t.Fatalf("err=%v", err)
	}
}

func TestResolverDomainFallback(t *testing.T) {
	resolver := Resolver{AllowDomain: true}
	principal := core.Principal{SubjectID: "u1", TenantIDs: []string{"t1"}}
	tenantID, err := resolver.Resolve(Input{Principal: principal, DomainTenant: "t1"})
	if err != nil || tenantID != "t1" {
		t.Fatalf("tenant=%q err=%v", tenantID, err)
	}
	if _, err := resolver.Resolve(Input{Principal: principal}); !errors.Is(err, core.ErrTenantRequired) {
		t.Fatalf("err=%v", err)
	}
}

func TestResolverPlatformAdminNeedsExplicitTenant(t *testing.T) {
	resolver := Resolver{}
	principal := core.Principal{SubjectID: "admin", TenantIDs: []string{"t1"}, PlatformAdmin: true}
	if _, err := resolver.Resolve(Input{Principal: principal, Selector: "t2"}); !errors.Is(err, core.ErrTenantForbidden) {
		t.Fatalf("err=%v", err)
	}
}
