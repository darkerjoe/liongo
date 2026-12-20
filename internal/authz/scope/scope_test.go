// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：scope_test.go
// +----------------------------------------------------------------------

package scope

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestApplyWhereAddsTenant(t *testing.T) {
	scope := core.AccessScope{TenantID: "t1", RowFilter: map[string]any{"owner_id": "u1"}}
	where, err := ApplyWhere(scope, map[string]any{"status": "published"})
	if err != nil {
		t.Fatal(err)
	}
	if where["tenant_id"] != "t1" || where["owner_id"] != "u1" || where["status"] != "published" {
		t.Fatalf("where = %+v", where)
	}
}

func TestApplyWhereRejectsConflict(t *testing.T) {
	if _, err := ApplyWhere(core.AccessScope{TenantID: "t1"}, map[string]any{"tenant_id": "t2"}); !errors.Is(err, core.ErrTenantForbidden) {
		t.Fatalf("err = %v", err)
	}
}

func TestRequireResource(t *testing.T) {
	scope := core.AccessScope{TenantID: "t1", ResourceIDs: []string{"a1"}}
	if err := RequireResource(scope, "a1"); err != nil {
		t.Fatal(err)
	}
	if err := RequireResource(scope, "a2"); err == nil {
		t.Fatal("expected resource rejection")
	}
	if err := RequireResource(core.AccessScope{TenantID: "t1"}, "anything"); err != nil {
		t.Fatal(err)
	}
}

func TestFromContextRequiresAllow(t *testing.T) {
	if _, err := FromContext(context.Background()); !errors.Is(err, core.ErrAuthorizationDenied) {
		t.Fatalf("err = %v", err)
	}
	ctx := core.WithDecision(context.Background(), core.Decision{Allow: true, Scope: core.AccessScope{TenantID: "t1"}})
	if scope, err := FromContext(ctx); err != nil || scope.TenantID != "t1" {
		t.Fatalf("scope=%+v err=%v", scope, err)
	}
}
