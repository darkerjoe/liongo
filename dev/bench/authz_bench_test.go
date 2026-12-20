// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：authz_bench_test.go
// +----------------------------------------------------------------------

package bench

import (
	"context"
	"fmt"
	"testing"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/authz/admin"
)

type authzStore interface {
	EnsureSchema(context.Context) error
	CreateRole(context.Context, string, string, string) (int64, error)
	CreatePermission(context.Context, admin.Permission) (int64, error)
	CreateAssignment(context.Context, admin.Assignment) error
}

func BenchmarkAuthorize(b *testing.B) {
	for _, target := range targets() {
		b.Run(target.name, func(b *testing.B) {
			db := target.open(b)
			defer db.Close()
			prefix := "bench_authz_"
			for _, table := range []string{"resource_grants", "audit_log", "role_inheritance", "subject_roles", "role_permissions", "permissions", "roles"} {
				_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + prefix + table)
			}
			defer func() {
				for _, table := range []string{"resource_grants", "audit_log", "role_inheritance", "subject_roles", "role_permissions", "permissions", "roles"} {
					_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + prefix + table)
				}
			}()
			raw, err := liongo.NewAuthorizer(target.name, map[string]any{
				"__db": db, "table_prefix": prefix, "audit": false,
			})
			if err != nil {
				b.Fatal(err)
			}
			store, ok := raw.(authzStore)
			if !ok {
				b.Fatalf("%s does not implement authz benchmark store", target.name)
			}
			ctx := context.Background()
			if err := store.EnsureSchema(ctx); err != nil {
				b.Fatal(err)
			}
			roleID, err := store.CreateRole(ctx, "t1", "reader", "Reader")
			if err != nil {
				b.Fatal(err)
			}
			permissionID, err := store.CreatePermission(ctx, admin.Permission{
				TenantID: "t1", ResourceType: "task", Action: "read", Effect: "allow",
				Fields: `{"read":["title"]}`,
			})
			if err != nil {
				b.Fatal(err)
			}
			one, two := "?", "?"
			if target.name == "postgres" {
				one, two = "$1", "$2"
			}
			if target.name == "sqlserver" {
				one, two = "@p1", "@p2"
			}
			if _, err := db.DB().ExecContext(ctx, fmt.Sprintf(
				"INSERT INTO %srole_permissions (role_id,permission_id) VALUES (%s,%s)", prefix, one, two),
				roleID, permissionID); err != nil {
				b.Fatal(err)
			}
			if err := store.CreateAssignment(ctx, admin.Assignment{
				TenantID: "t1", SubjectType: "user", SubjectID: "u1", RoleID: roleID,
			}); err != nil {
				b.Fatal(err)
			}
			request := core.AuthzRequest{
				Subject:  core.Subject{ID: "u1", Type: "user", TenantID: "t1"},
				Resource: core.Resource{Type: "task", ID: "a1", TenantID: "t1"},
				Action:   "read",
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				decision, err := raw.Authorize(ctx, request)
				if err != nil {
					b.Fatal(err)
				}
				if !decision.Allow {
					b.Fatal("denied")
				}
			}
		})
	}
}
