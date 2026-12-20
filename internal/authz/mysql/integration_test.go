// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：integration_test.go
// +----------------------------------------------------------------------

package mysql

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/db"
)

type failingAudit struct{}

func (failingAudit) Record(context.Context, core.DecisionRecord) error {
	return errors.New("audit unavailable")
}

type testMetrics struct {
	decisions int
	durations int
	errors    int
}

func (m *testMetrics) Counter(name string, delta int64, tags map[string]string) {
	if name == "liongo_authz_decisions_total" {
		m.decisions += int(delta)
	}
	if name == "liongo_authz_errors_total" {
		m.errors += int(delta)
	}
}
func (m *testMetrics) Histogram(string, float64, map[string]string) { m.durations++ }
func (m *testMetrics) Gauge(string, float64, map[string]string)     {}

func TestAuthorizerAuditFailureIsClosed(t *testing.T) {
	dsn := os.Getenv("LIONGO_AUTHZ_MYSQL_DSN")
	if dsn == "" {
		dsn = os.Getenv("LIONGO_MYSQL_DSN")
	}
	if dsn == "" {
		t.Skip("LIONGO_AUTHZ_MYSQL_DSN / LIONGO_MYSQL_DSN is not set")
	}
	database, err := db.NewMysql(map[string]any{"dsn": dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	authorizer, err := New(map[string]any{"__db": database, "table_prefix": "authz_auditfail_", "__audit": failingAudit{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := authorizer.(*Authorizer).EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	decision, err := authorizer.Authorize(context.Background(), core.AuthzRequest{
		Subject:  core.Subject{ID: "admin", TenantID: "t1", PlatformAdmin: true},
		Resource: core.Resource{Type: "task", ID: "t1", TenantID: "t1"},
		Action:   "task:read",
	})
	if err == nil || decision.Allow {
		t.Fatalf("decision=%+v err=%v", decision, err)
	}
	if !errors.Is(err, core.ErrAuthorizationUnavailable) {
		t.Fatalf("err=%v", err)
	}
}

func TestAuthorizerMySQLIntegration(t *testing.T) {
	dsn := os.Getenv("LIONGO_AUTHZ_MYSQL_DSN")
	if dsn == "" {
		dsn = os.Getenv("LIONGO_MYSQL_DSN")
	}
	if dsn == "" {
		t.Skip("LIONGO_AUTHZ_MYSQL_DSN / LIONGO_MYSQL_DSN is not set")
	}
	database, err := db.NewMysql(map[string]any{"dsn": dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	metrics := &testMetrics{}
	authorizer, err := New(map[string]any{"__db": database, "table_prefix": "authz_it_", "audit": true, "__metrics": metrics})
	if err != nil {
		t.Fatal(err)
	}
	mysql := authorizer.(*Authorizer)
	for _, table := range []string{"role_inheritance", "subject_roles", "role_permissions", "permissions", "roles", "resource_grants"} {
		_, _ = database.DB().Exec("DROP TABLE IF EXISTS authz_it_" + table)
	}
	if err := mysql.EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) int64 {
		result, err := database.DB().Exec(query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := result.LastInsertId()
		return id
	}
	roleID := exec(`INSERT INTO authz_it_roles (tenant_id, code, name) VALUES (?,?,?)`, "t1", "editor", "Editor")
	permissionID := exec(`INSERT INTO authz_it_permissions (tenant_id,resource_type,action,effect,fields_json,version) VALUES (?,?,?,?,?,?)`,
		"t1", "article", "read", "allow", `{"read":["title"],"write":[]}`, 1)
	exec(`INSERT INTO authz_it_role_permissions (role_id, permission_id) VALUES (?,?)`, roleID, permissionID)
	exec(`INSERT INTO authz_it_subject_roles (tenant_id,subject_type,subject_id,role_id) VALUES (?,?,?,?)`, "t1", "user", "u1", roleID)

	decision, err := mysql.Authorize(context.Background(), core.AuthzRequest{
		Subject:  core.Subject{ID: "u1", Type: "user", TenantID: "t1"},
		Resource: core.Resource{Type: "article", ID: "a1", TenantID: "t1"},
		Action:   "read",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allow || len(decision.Fields.Read) != 1 || decision.Fields.Read[0] != "title" {
		t.Fatalf("decision = %+v", decision)
	}
	if metrics.decisions == 0 || metrics.durations == 0 {
		t.Fatalf("metrics = %+v", metrics)
	}
	var auditCount int
	if err := database.DB().QueryRow("SELECT COUNT(*) FROM authz_it_audit_log WHERE tenant_id='t1'").Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount == 0 {
		t.Fatal("audit record missing")
	}

	denied, err := mysql.Authorize(context.Background(), core.AuthzRequest{
		Subject:  core.Subject{ID: "u1", Type: "user", TenantID: "t1"},
		Resource: core.Resource{Type: "article", ID: "a1", TenantID: "t2"},
		Action:   "read",
	})
	if err != nil || denied.Allow {
		t.Fatalf("cross tenant decision = %+v err=%v", denied, err)
	}

	if err := mysql.Grant(context.Background(), "t1", "user", "u2", "article", "a1", "read"); err != nil {
		t.Fatal(err)
	}
	granted, err := mysql.Authorize(context.Background(), core.AuthzRequest{
		Subject:  core.Subject{ID: "u2", Type: "user", TenantID: "t1"},
		Resource: core.Resource{Type: "article", ID: "a1", TenantID: "t1"},
		Action:   "read",
	})
	if err != nil || !granted.Allow {
		t.Fatalf("grant decision = %+v err=%v", granted, err)
	}
}
