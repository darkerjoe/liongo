// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：get_test.go
// +----------------------------------------------------------------------

package service_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/infra"
	"github.com/darkerjoe/liongo/v8/dev/examples/authz-task/service"
	authzmysql "github.com/darkerjoe/liongo/v8/internal/authz/mysql"
	authztenant "github.com/darkerjoe/liongo/v8/internal/authz/tenant"
	"github.com/darkerjoe/liongo/v8/internal/db"
)

func TestServiceAuthorizationChain(t *testing.T) {
	dsn := os.Getenv("LIONGO_AUTHZ_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LIONGO_AUTHZ_MYSQL_DSN is not set")
	}
	database, err := db.NewMysql(map[string]any{"dsn": dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	authorizer, err := authzmysql.New(map[string]any{"__db": database, "table_prefix": "authz_demo_"})
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"role_inheritance", "subject_roles", "role_permissions", "permissions", "roles", "resource_grants", "tasks"} {
		_, _ = database.DB().Exec("DROP TABLE IF EXISTS authz_demo_" + table)
	}
	if err := authorizer.(*authzmysql.Authorizer).EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, err = database.DB().Exec(`CREATE TABLE authz_demo_tasks (
		id VARCHAR(64) PRIMARY KEY, tenant_id VARCHAR(64) NOT NULL, owner_id VARCHAR(64) NOT NULL,
		title VARCHAR(255) NOT NULL, secret VARCHAR(255) NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.DB().Exec(`INSERT INTO authz_demo_tasks (id,tenant_id,owner_id,title,secret) VALUES
		('task1','t1','u1','Title 1','Secret 1'),('task2','t2','u2','Title 2','Secret 2')`); err != nil {
		t.Fatal(err)
	}
	roleResult, err := database.DB().Exec(`INSERT INTO authz_demo_roles (tenant_id,code,name) VALUES ('t1','reader','Reader')`)
	if err != nil {
		t.Fatal(err)
	}
	roleID, _ := roleResult.LastInsertId()
	permissionResult, err := database.DB().Exec(`INSERT INTO authz_demo_permissions
		(tenant_id,resource_type,action,effect,fields_json,version) VALUES ('t1','task','task:read','allow','{"read":["title"]}',1)`)
	if err != nil {
		t.Fatal(err)
	}
	permissionID, _ := permissionResult.LastInsertId()
	if _, err := database.DB().Exec(`INSERT INTO authz_demo_role_permissions (role_id,permission_id) VALUES (?,?)`, roleID, permissionID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.DB().Exec(`INSERT INTO authz_demo_subject_roles (tenant_id,subject_type,subject_id,role_id) VALUES ('t1','user','u1',?)`, roleID); err != nil {
		t.Fatal(err)
	}
	repo, err := infra.NewRepository(database, "authz_demo_tasks")
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewGet(authorizer, authztenant.Resolver{}, repo)
	principal := core.Principal{SubjectID: "u1", SubjectType: "user", HomeTenantID: "t1", TenantIDs: []string{"t1"}}
	result, err := svc.Execute(context.Background(), principal, "t1", "task1")
	if err != nil {
		t.Fatal(err)
	}
	if result["title"] != "Title 1" {
		t.Fatalf("result = %+v", result)
	}
	if _, ok := result["secret"]; ok {
		t.Fatalf("secret leaked: %+v", result)
	}
	if _, err := svc.Execute(context.Background(), principal, "t2", "task2"); !errors.Is(err, core.ErrTenantForbidden) {
		t.Fatalf("cross tenant err = %v", err)
	}
	other := core.Principal{SubjectID: "u2", SubjectType: "user", HomeTenantID: "t1", TenantIDs: []string{"t1"}}
	if _, err := svc.Execute(context.Background(), other, "t1", "task1"); !errors.Is(err, core.ErrAuthorizationDenied) {
		t.Fatalf("unauthorized err = %v", err)
	}
}
