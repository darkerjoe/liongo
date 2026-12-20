// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：sqlite_integration_test.go
// +----------------------------------------------------------------------

package mysql

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/authz/admin"
	"github.com/darkerjoe/liongo/v8/internal/db/sqlite"
)

func TestSQLiteAuthorizer(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "authz.db")
	database, err := sqlite.New(map[string]any{"dsn": dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	prefix := "authz_sqlite_it_"
	authorizer, err := NewSQLite(map[string]any{"__db": database, "table_prefix": prefix, "audit": true})
	if err != nil {
		t.Fatal(err)
	}
	auth := authorizer.(*Authorizer)
	ctx := context.Background()
	if err := auth.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	roleID, err := auth.CreateRole(ctx, "t1", "reader", "Reader")
	if err != nil {
		t.Fatal(err)
	}
	permissionID, err := auth.CreatePermission(ctx, admin.Permission{
		TenantID: "t1", ResourceType: "task", Action: "read", Effect: "allow",
		Fields: `{"read":["title"]}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.DB().ExecContext(ctx, fmt.Sprintf(
		"INSERT INTO %srole_permissions (role_id,permission_id) VALUES (?,?)", prefix), roleID, permissionID); err != nil {
		t.Fatal(err)
	}
	if err := auth.CreateAssignment(ctx, admin.Assignment{
		TenantID: "t1", SubjectType: "user", SubjectID: "u1", RoleID: roleID,
	}); err != nil {
		t.Fatal(err)
	}
	decision, err := auth.Authorize(ctx, core.AuthzRequest{
		Subject:  core.Subject{ID: "u1", Type: "user", TenantID: "t1"},
		Resource: core.Resource{Type: "task", ID: "a1", TenantID: "t1"},
		Action:   "read",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allow || len(decision.Fields.Read) != 1 || decision.Fields.Read[0] != "title" {
		t.Fatalf("decision=%+v", decision)
	}
	records, err := auth.ListAudit(ctx, "t1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 {
		t.Fatal("audit record missing")
	}
	if _, err := auth.PruneAudit(ctx, time.Now().Add(time.Hour), 10); err != nil {
		t.Fatal(err)
	}
}
