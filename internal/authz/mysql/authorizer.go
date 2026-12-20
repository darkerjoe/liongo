// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package mysql 提供 Liongo 原生 RBAC + 受限 ABAC + 资源 ACL 驱动。
// +----------------------------------------------------------------------

// Package mysql 提供 Liongo 原生 RBAC + 受限 ABAC + 资源 ACL 驱动。
package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dbkit"
	"github.com/google/uuid"
)

func init() {
	core.RegisterAuthorizer("mysql", New)
	core.RegisterAuthorizer("postgres", NewPostgres)
	core.RegisterAuthorizer("sqlite", NewSQLite)
	core.RegisterAuthorizer("sqlserver", NewSQLServer)
}

var (
	_ core.Authorizer     = (*Authorizer)(nil)
	_ core.PolicyAdmin    = (*Authorizer)(nil)
	_ core.ResourceLister = (*Authorizer)(nil)
)

type config struct {
	Prefix string
}

type Authorizer struct {
	db      core.Db
	prefix  string
	audit   core.AuditSink
	metrics core.Metrics
	dialect string
}

// New 创建原生 MySQL 权限驱动；db 通过 config["__db"] 注入。
func New(raw map[string]any) (core.Authorizer, error) {
	return newAuthorizer(raw, "mysql")
}

// NewPostgres 创建 PostgreSQL 方言授权驱动。
func NewPostgres(raw map[string]any) (core.Authorizer, error) {
	return newAuthorizer(raw, "postgres")
}

// NewSQLite 创建 SQLite 方言授权驱动。
func NewSQLite(raw map[string]any) (core.Authorizer, error) {
	return newAuthorizer(raw, "sqlite")
}

// NewSQLServer 创建 SQL Server 方言授权驱动。
func NewSQLServer(raw map[string]any) (core.Authorizer, error) {
	return newAuthorizer(raw, "sqlserver")
}

func newAuthorizer(raw map[string]any, dialect string) (core.Authorizer, error) {
	db, _ := raw["__db"].(core.Db)
	if db == nil {
		return nil, errors.New("authz: database is required")
	}
	prefix := "authz_"
	if value, ok := raw["table_prefix"].(string); ok && value != "" {
		prefix = value
	}
	if !validPrefix(prefix) {
		return nil, fmt.Errorf("authz mysql: invalid table_prefix %q", prefix)
	}
	authorizer := &Authorizer{db: db, prefix: prefix, dialect: dialect}
	if audit, ok := raw["__audit"].(core.AuditSink); ok {
		authorizer.audit = audit
	}
	if enabled, _ := raw["audit"].(bool); enabled && authorizer.audit == nil {
		audit, err := newAuditSink(db, prefix, dialect)
		if err != nil {
			return nil, err
		}
		authorizer.audit = audit
	}
	if metrics, ok := raw["__metrics"].(core.Metrics); ok {
		authorizer.metrics = metrics
	}
	return authorizer, nil
}

func (a *Authorizer) bind(query string) string {
	switch a.dialect {
	case "postgres":
		if rebound, err := dbkit.Rebind(query, dbkit.PostgresDialect{}); err == nil {
			return rebound
		}
	case "sqlserver":
		if rebound, err := dbkit.Rebind(query, dbkit.SQLServerDialect{}); err == nil {
			return rebound
		}
	}
	return query
}

func (a *Authorizer) execContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return a.db.DB().ExecContext(ctx, a.bind(query), args...)
}

func (a *Authorizer) queryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return a.db.DB().QueryContext(ctx, a.bind(query), args...)
}

func (a *Authorizer) queryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return a.db.DB().QueryRowContext(ctx, a.bind(query), args...)
}

func validPrefix(prefix string) bool {
	if prefix == "" {
		return false
	}
	for _, char := range prefix {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_' {
			continue
		}
		return false
	}
	return true
}

// EnsureSchema 创建权限表；生产环境应由迁移工具执行。
func (a *Authorizer) EnsureSchema(ctx context.Context) error {
	if a.dialect == "postgres" {
		return a.ensurePostgresSchema(ctx)
	}
	if a.dialect == "sqlite" {
		return a.ensureSQLiteSchema(ctx)
	}
	if a.dialect == "sqlserver" {
		return a.ensureSQLServerSchema(ctx)
	}
	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %sroles (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			tenant_id VARCHAR(64) NOT NULL,
			code VARCHAR(128) NOT NULL,
			name VARCHAR(255) NOT NULL DEFAULT '',
			PRIMARY KEY (id),
			UNIQUE KEY uk_authz_role (tenant_id, code)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %spermissions (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			tenant_id VARCHAR(64) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			effect VARCHAR(8) NOT NULL DEFAULT 'allow',
			condition_json TEXT NULL,
			fields_json TEXT NULL,
			version BIGINT NOT NULL DEFAULT 1,
			PRIMARY KEY (id),
			KEY idx_authz_permission (tenant_id, resource_type, action)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %srole_permissions (
			role_id BIGINT UNSIGNED NOT NULL,
			permission_id BIGINT UNSIGNED NOT NULL,
			PRIMARY KEY (role_id, permission_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %ssubject_roles (
			tenant_id VARCHAR(64) NOT NULL,
			subject_type VARCHAR(32) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			role_id BIGINT UNSIGNED NOT NULL,
			PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %srole_inheritance (
			parent_role_id BIGINT UNSIGNED NOT NULL,
			child_role_id BIGINT UNSIGNED NOT NULL,
			PRIMARY KEY (parent_role_id, child_role_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %saudit_log (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			decision_id VARCHAR(64) NOT NULL,
			request_id VARCHAR(64) NOT NULL DEFAULT '',
			tenant_id VARCHAR(64) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			resource_id VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			allow_flag TINYINT(1) NOT NULL,
			reason VARCHAR(512) NOT NULL DEFAULT '',
			policy_version VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_authz_audit_tenant (tenant_id, created_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %sresource_grants (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			tenant_id VARCHAR(64) NOT NULL,
			subject_type VARCHAR(32) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			resource_id VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			PRIMARY KEY (id),
			UNIQUE KEY uk_authz_grant (tenant_id, subject_type, subject_id, resource_type, resource_id, action),
			KEY idx_authz_grant_resource (tenant_id, resource_type, resource_id, action)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, a.prefix),
	}
	for _, statement := range statements {
		if _, err := a.execContext(ctx, statement); err != nil {
			return fmt.Errorf("authz mysql: ensure schema: %w", err)
		}
	}
	// 兼容早期骨架表结构。
	if _, err := a.execContext(ctx, fmt.Sprintf(
		`ALTER TABLE %spermissions ADD COLUMN fields_json TEXT NULL`, a.prefix)); err != nil &&
		!strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
		return fmt.Errorf("authz mysql: add fields_json: %w", err)
	}
	return nil
}

func (a *Authorizer) ensurePostgresSchema(ctx context.Context) error {
	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %sroles (
			id BIGSERIAL PRIMARY KEY,
			tenant_id VARCHAR(64) NOT NULL,
			code VARCHAR(128) NOT NULL,
			name VARCHAR(255) NOT NULL DEFAULT '',
			UNIQUE (tenant_id, code)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %spermissions (
			id BIGSERIAL PRIMARY KEY,
			tenant_id VARCHAR(64) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			effect VARCHAR(8) NOT NULL DEFAULT 'allow',
			condition_json TEXT NULL,
			fields_json TEXT NULL,
			version BIGINT NOT NULL DEFAULT 1
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %srole_permissions (
			role_id BIGINT NOT NULL,
			permission_id BIGINT NOT NULL,
			PRIMARY KEY (role_id, permission_id)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %ssubject_roles (
			tenant_id VARCHAR(64) NOT NULL,
			subject_type VARCHAR(32) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			role_id BIGINT NOT NULL,
			PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %srole_inheritance (
			parent_role_id BIGINT NOT NULL,
			child_role_id BIGINT NOT NULL,
			PRIMARY KEY (parent_role_id, child_role_id)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %saudit_log (
			id BIGSERIAL PRIMARY KEY,
			decision_id VARCHAR(64) NOT NULL,
			request_id VARCHAR(64) NOT NULL DEFAULT '',
			tenant_id VARCHAR(64) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			resource_id VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			allow_flag BOOLEAN NOT NULL,
			reason VARCHAR(512) NOT NULL DEFAULT '',
			policy_version VARCHAR(64) NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %sresource_grants (
			id BIGSERIAL PRIMARY KEY,
			tenant_id VARCHAR(64) NOT NULL,
			subject_type VARCHAR(32) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			resource_id VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			UNIQUE (tenant_id, subject_type, subject_id, resource_type, resource_id, action)
		)`, a.prefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS %sidx_permission ON %spermissions (tenant_id, resource_type, action)`, a.prefix, a.prefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS %sidx_audit_tenant ON %saudit_log (tenant_id, created_at)`, a.prefix, a.prefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS %sidx_grant_resource ON %sresource_grants (tenant_id, resource_type, resource_id, action)`, a.prefix, a.prefix),
	}
	for _, statement := range statements {
		if _, err := a.db.DB().ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("authz postgres: ensure schema: %w", err)
		}
	}
	return nil
}

func (a *Authorizer) ensureSQLiteSchema(ctx context.Context) error {
	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %sroles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id TEXT NOT NULL,
			code TEXT NOT NULL,
			name TEXT NOT NULL DEFAULT '',
			UNIQUE (tenant_id, code)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %spermissions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id TEXT NOT NULL,
			resource_type TEXT NOT NULL,
			action TEXT NOT NULL,
			effect TEXT NOT NULL DEFAULT 'allow',
			condition_json TEXT NULL,
			fields_json TEXT NULL,
			version INTEGER NOT NULL DEFAULT 1
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %srole_permissions (
			role_id INTEGER NOT NULL,
			permission_id INTEGER NOT NULL,
			PRIMARY KEY (role_id, permission_id)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %ssubject_roles (
			tenant_id TEXT NOT NULL,
			subject_type TEXT NOT NULL,
			subject_id TEXT NOT NULL,
			role_id INTEGER NOT NULL,
			PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %srole_inheritance (
			parent_role_id INTEGER NOT NULL,
			child_role_id INTEGER NOT NULL,
			PRIMARY KEY (parent_role_id, child_role_id)
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %saudit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			decision_id TEXT NOT NULL,
			request_id TEXT NOT NULL DEFAULT '',
			tenant_id TEXT NOT NULL,
			subject_id TEXT NOT NULL,
			resource_type TEXT NOT NULL,
			resource_id TEXT NOT NULL,
			action TEXT NOT NULL,
			allow_flag INTEGER NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			policy_version TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`, a.prefix),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %sresource_grants (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id TEXT NOT NULL,
			subject_type TEXT NOT NULL,
			subject_id TEXT NOT NULL,
			resource_type TEXT NOT NULL,
			resource_id TEXT NOT NULL,
			action TEXT NOT NULL,
			UNIQUE (tenant_id, subject_type, subject_id, resource_type, resource_id, action)
		)`, a.prefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS %sidx_permission ON %spermissions (tenant_id, resource_type, action)`, a.prefix, a.prefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS %sidx_audit_tenant ON %saudit_log (tenant_id, created_at)`, a.prefix, a.prefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS %sidx_grant_resource ON %sresource_grants (tenant_id, resource_type, resource_id, action)`, a.prefix, a.prefix),
	}
	for _, statement := range statements {
		if _, err := a.db.DB().ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("authz sqlite: ensure schema: %w", err)
		}
	}
	return nil
}

func (a *Authorizer) ensureSQLServerSchema(ctx context.Context) error {
	statements := []string{
		fmt.Sprintf(`IF OBJECT_ID('%sroles','U') IS NULL CREATE TABLE %sroles (
			id BIGINT IDENTITY(1,1) PRIMARY KEY,
			tenant_id VARCHAR(64) NOT NULL,
			code VARCHAR(128) NOT NULL,
			name VARCHAR(255) NOT NULL DEFAULT '',
			CONSTRAINT uk_%sroles UNIQUE (tenant_id, code)
		)`, a.prefix, a.prefix, a.prefix),
		fmt.Sprintf(`IF OBJECT_ID('%spermissions','U') IS NULL CREATE TABLE %spermissions (
			id BIGINT IDENTITY(1,1) PRIMARY KEY,
			tenant_id VARCHAR(64) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			effect VARCHAR(8) NOT NULL DEFAULT 'allow',
			condition_json NVARCHAR(MAX) NULL,
			fields_json NVARCHAR(MAX) NULL,
			version BIGINT NOT NULL DEFAULT 1
		)`, a.prefix, a.prefix),
		fmt.Sprintf(`IF OBJECT_ID('%srole_permissions','U') IS NULL CREATE TABLE %srole_permissions (
			role_id BIGINT NOT NULL,
			permission_id BIGINT NOT NULL,
			PRIMARY KEY (role_id, permission_id)
		)`, a.prefix, a.prefix),
		fmt.Sprintf(`IF OBJECT_ID('%ssubject_roles','U') IS NULL CREATE TABLE %ssubject_roles (
			tenant_id VARCHAR(64) NOT NULL,
			subject_type VARCHAR(32) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			role_id BIGINT NOT NULL,
			PRIMARY KEY (tenant_id, subject_type, subject_id, role_id)
		)`, a.prefix, a.prefix),
		fmt.Sprintf(`IF OBJECT_ID('%srole_inheritance','U') IS NULL CREATE TABLE %srole_inheritance (
			parent_role_id BIGINT NOT NULL,
			child_role_id BIGINT NOT NULL,
			PRIMARY KEY (parent_role_id, child_role_id)
		)`, a.prefix, a.prefix),
		fmt.Sprintf(`IF OBJECT_ID('%saudit_log','U') IS NULL CREATE TABLE %saudit_log (
			id BIGINT IDENTITY(1,1) PRIMARY KEY,
			decision_id VARCHAR(64) NOT NULL,
			request_id VARCHAR(64) NOT NULL DEFAULT '',
			tenant_id VARCHAR(64) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			resource_id VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			allow_flag BIT NOT NULL,
			reason VARCHAR(512) NOT NULL DEFAULT '',
			policy_version VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME()
		)`, a.prefix, a.prefix),
		fmt.Sprintf(`IF OBJECT_ID('%sresource_grants','U') IS NULL CREATE TABLE %sresource_grants (
			id BIGINT IDENTITY(1,1) PRIMARY KEY,
			tenant_id VARCHAR(64) NOT NULL,
			subject_type VARCHAR(32) NOT NULL,
			subject_id VARCHAR(128) NOT NULL,
			resource_type VARCHAR(128) NOT NULL,
			resource_id VARCHAR(128) NOT NULL,
			action VARCHAR(128) NOT NULL,
			CONSTRAINT uk_%sgrants UNIQUE (tenant_id, subject_type, subject_id, resource_type, resource_id, action)
		)`, a.prefix, a.prefix, a.prefix),
		fmt.Sprintf(`IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name='%sidx_permission' AND object_id=OBJECT_ID('%spermissions'))
			CREATE INDEX %sidx_permission ON %spermissions (tenant_id, resource_type, action)`,
			a.prefix, a.prefix, a.prefix, a.prefix),
		fmt.Sprintf(`IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name='%sidx_audit_tenant' AND object_id=OBJECT_ID('%saudit_log'))
			CREATE INDEX %sidx_audit_tenant ON %saudit_log (tenant_id, created_at)`,
			a.prefix, a.prefix, a.prefix, a.prefix),
		fmt.Sprintf(`IF NOT EXISTS (SELECT 1 FROM sys.indexes WHERE name='%sidx_grant_resource' AND object_id=OBJECT_ID('%sresource_grants'))
			CREATE INDEX %sidx_grant_resource ON %sresource_grants (tenant_id, resource_type, resource_id, action)`,
			a.prefix, a.prefix, a.prefix, a.prefix),
	}
	for _, statement := range statements {
		if _, err := a.db.DB().ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("authz sqlserver: ensure schema: %w", err)
		}
	}
	return nil
}

func (a *Authorizer) BatchAuthorize(ctx context.Context, requests []core.AuthzRequest) ([]core.Decision, error) {
	decisions := make([]core.Decision, 0, len(requests))
	for _, req := range requests {
		decision, err := a.Authorize(ctx, req)
		if err != nil {
			return nil, err
		}
		decisions = append(decisions, decision)
	}
	return decisions, nil
}

func (a *Authorizer) Authorize(ctx context.Context, req core.AuthzRequest) (decision core.Decision, err error) {
	start := time.Now()
	defer func() {
		if a.metrics == nil {
			return
		}
		tags := map[string]string{"driver": "mysql", "allow": strconv.FormatBool(decision.Allow)}
		a.metrics.Counter("liongo_authz_decisions_total", 1, tags)
		a.metrics.Histogram("liongo_authz_duration_seconds", time.Since(start).Seconds(), map[string]string{"driver": "mysql"})
		if err != nil {
			a.metrics.Counter("liongo_authz_errors_total", 1, map[string]string{"driver": "mysql"})
		}
	}()
	decision, err = a.authorize(ctx, req)
	if err != nil {
		return core.Decision{Allow: false, Reason: err.Error()}, err
	}
	if a.audit != nil {
		record := core.DecisionRecord{
			DecisionID: uuid.NewString(), SubjectID: req.Subject.ID,
			TenantID: req.Subject.TenantID, ResourceType: req.Resource.Type,
			ResourceID: req.Resource.ID, Action: req.Action,
			Allow: decision.Allow, Reason: decision.Reason,
			PolicyVersion: decision.PolicyVersion,
		}
		if err := a.audit.Record(ctx, record); err != nil {
			return core.Decision{Allow: false, Reason: "audit failed"}, fmt.Errorf("%w: audit: %v", core.ErrAuthorizationUnavailable, err)
		}
	}
	return decision, nil
}

func (a *Authorizer) authorize(ctx context.Context, req core.AuthzRequest) (core.Decision, error) {
	if req.Subject.ID == "" || req.Subject.TenantID == "" {
		return core.Decision{}, fmt.Errorf("%w: subject/tenant required", core.ErrTenantRequired)
	}
	if req.Resource.Type == "" || req.Action == "" {
		return core.Decision{}, fmt.Errorf("%w: resource type/action required", core.ErrPolicyInvalid)
	}
	if req.Resource.TenantID != "" && req.Resource.TenantID != req.Subject.TenantID && !req.Subject.PlatformAdmin {
		return core.Decision{Allow: false, Reason: "cross-tenant denied"}, nil
	}
	scope := core.AccessScope{TenantID: req.Subject.TenantID}
	if req.Subject.PlatformAdmin {
		return core.Decision{
			Allow: true, Reason: "platform_admin", Scope: scope,
			Fields: core.FieldSet{Read: []string{"*"}, Write: []string{"*"}},
		}, nil
	}

	roles, err := a.roles(ctx, req.Subject)
	if err != nil {
		return core.Decision{}, err
	}
	allowed, denied, version, fields, err := a.permissions(ctx, req, roles)
	if err != nil {
		return core.Decision{}, err
	}
	if denied {
		return core.Decision{Allow: false, Reason: "explicit deny", PolicyVersion: version, Scope: scope}, nil
	}
	if allowed {
		return core.Decision{Allow: true, Reason: "role permission", PolicyVersion: version, Scope: scope, Fields: fields}, nil
	}
	granted, err := a.grants(ctx, req, roles)
	if err != nil {
		return core.Decision{}, err
	}
	if granted {
		return core.Decision{Allow: true, Reason: "resource grant", Scope: scope}, nil
	}
	return core.Decision{Allow: false, Reason: "no matching policy", Scope: scope}, nil
}

func (a *Authorizer) roles(ctx context.Context, subject core.Subject) ([]int64, error) {
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT role_id FROM %ssubject_roles WHERE tenant_id=? AND subject_type=? AND subject_id=?`,
		a.prefix), subject.TenantID, subject.Type, subject.ID)
	if err != nil {
		return nil, fmt.Errorf("authz mysql: roles: %w", err)
	}
	defer rows.Close()
	seen := map[int64]bool{}
	var roles []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if !seen[id] {
			seen[id] = true
			roles = append(roles, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for depth := 0; depth < 64 && len(roles) > 0; depth++ {
		next, err := a.children(ctx, roles)
		if err != nil {
			return nil, err
		}
		added := false
		for _, id := range next {
			if !seen[id] {
				seen[id] = true
				roles = append(roles, id)
				added = true
			}
		}
		if !added {
			break
		}
	}
	return roles, nil
}

func (a *Authorizer) children(ctx context.Context, roles []int64) ([]int64, error) {
	if len(roles) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(roles)), ",")
	args := make([]any, len(roles))
	for i, id := range roles {
		args[i] = id
	}
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT child_role_id FROM %srole_inheritance WHERE parent_role_id IN (%s)`,
		a.prefix, placeholders), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var children []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		children = append(children, id)
	}
	return children, rows.Err()
}

type permissionRow struct {
	resourceType string
	action       string
	effect       string
	condition    string
	fields       string
	version      int64
}

func (a *Authorizer) permissions(ctx context.Context, req core.AuthzRequest, roles []int64) (bool, bool, string, core.FieldSet, error) {
	if len(roles) == 0 {
		return false, false, "", core.FieldSet{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(roles)), ",")
	args := []any{req.Subject.TenantID}
	for _, id := range roles {
		args = append(args, id)
	}
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT p.resource_type,p.action,p.effect,COALESCE(p.condition_json,''),COALESCE(p.fields_json,''),p.version
		 FROM %spermissions p JOIN %srole_permissions rp ON rp.permission_id=p.id
		 WHERE p.tenant_id=? AND rp.role_id IN (%s)`, a.prefix, a.prefix, placeholders), args...)
	if err != nil {
		return false, false, "", core.FieldSet{}, fmt.Errorf("authz mysql: permissions: %w", err)
	}
	defer rows.Close()
	allowed, denied := false, false
	version := ""
	var allowedFields core.FieldSet
	for rows.Next() {
		var row permissionRow
		if err := rows.Scan(&row.resourceType, &row.action, &row.effect, &row.condition, &row.fields, &row.version); err != nil {
			return false, false, "", core.FieldSet{}, err
		}
		version = fmt.Sprint(row.version)
		if !match(row.resourceType, req.Resource.Type) || !match(row.action, req.Action) {
			continue
		}
		ok, err := conditionMatches(row.condition, req)
		if err != nil {
			return false, false, version, core.FieldSet{}, err
		}
		if !ok {
			continue
		}
		if strings.EqualFold(row.effect, "deny") {
			denied = true
			continue
		}
		allowed = true
		fields, err := decodeFields(row.fields)
		if err != nil {
			return false, false, version, core.FieldSet{}, err
		}
		allowedFields.Read = appendUnique(allowedFields.Read, fields.Read...)
		allowedFields.Write = appendUnique(allowedFields.Write, fields.Write...)
	}
	return allowed, denied, version, allowedFields, rows.Err()
}

func (a *Authorizer) grants(ctx context.Context, req core.AuthzRequest, roles []int64) (bool, error) {
	args := []any{req.Subject.TenantID, req.Resource.Type, req.Resource.ID, req.Action,
		req.Subject.Type, req.Subject.ID}
	selectClause := "SELECT 1"
	if a.dialect == "sqlserver" {
		selectClause = "SELECT TOP 1 1"
	}
	query := fmt.Sprintf(`%s FROM %sresource_grants
		WHERE tenant_id=? AND resource_type=? AND resource_id IN (?, '*') AND action IN (?, '*')
		AND ((subject_type=? AND subject_id=?)`, selectClause, a.prefix)
	if len(roles) > 0 {
		query += " OR (subject_type='role' AND subject_id IN (" + strings.TrimSuffix(strings.Repeat("?,", len(roles)), ",") + "))"
		for _, id := range roles {
			args = append(args, fmt.Sprint(id))
		}
	}
	query += ")"
	if a.dialect != "sqlserver" {
		query += " LIMIT 1"
	}
	var one int
	err := a.queryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("authz mysql: grants: %w", err)
	}
	return true, nil
}

func match(policy, actual string) bool {
	return policy == "*" || policy == actual
}

func conditionMatches(raw string, req core.AuthzRequest) (bool, error) {
	if strings.TrimSpace(raw) == "" {
		return true, nil
	}
	var condition map[string]any
	if err := json.Unmarshal([]byte(raw), &condition); err != nil {
		return false, fmt.Errorf("%w: condition: %v", core.ErrPolicyInvalid, err)
	}
	for key, value := range condition {
		switch key {
		case "owner":
			if truthy(value) && stringAttr(req.Resource.Attributes, "owner_id") != req.Subject.ID {
				return false, nil
			}
		case "tenant":
			if truthy(value) && req.Resource.TenantID != req.Subject.TenantID {
				return false, nil
			}
		case "status":
			if !contains(value, stringAttr(req.Resource.Attributes, "status")) {
				return false, nil
			}
		case "department":
			if fmt.Sprint(value) != stringAttr(req.Subject.Attributes, "department_id") {
				return false, nil
			}
		case "time_window":
			window, ok := value.(map[string]any)
			if !ok {
				return false, fmt.Errorf("%w: time_window must be object", core.ErrPolicyInvalid)
			}
			now := time.Now()
			start, err := parseTime(window["start"])
			if err != nil || now.Before(start) {
				return false, nil
			}
			end, err := parseTime(window["end"])
			if err != nil || now.After(end) {
				return false, nil
			}
		default:
			return false, fmt.Errorf("%w: unsupported condition %q", core.ErrPolicyInvalid, key)
		}
	}
	return true, nil
}

func decodeFields(raw string) (core.FieldSet, error) {
	if strings.TrimSpace(raw) == "" {
		return core.FieldSet{}, nil
	}
	var value struct {
		Read  []string `json:"read"`
		Write []string `json:"write"`
	}
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return core.FieldSet{}, fmt.Errorf("%w: fields: %v", core.ErrPolicyInvalid, err)
	}
	return core.FieldSet{Read: value.Read, Write: value.Write}, nil
}

func appendUnique(items []string, values ...string) []string {
	for _, value := range values {
		found := false
		for _, item := range items {
			if item == value {
				found = true
				break
			}
		}
		if !found {
			items = append(items, value)
		}
	}
	return items
}

func parseTime(value any) (time.Time, error) {
	text, ok := value.(string)
	if !ok {
		return time.Time{}, errors.New("time must be string")
	}
	return time.Parse(time.RFC3339, text)
}

func truthy(value any) bool {
	flag, ok := value.(bool)
	return !ok || flag
}

func contains(value any, actual string) bool {
	switch items := value.(type) {
	case string:
		return items == actual
	case []any:
		for _, item := range items {
			if fmt.Sprint(item) == actual {
				return true
			}
		}
	}
	return false
}

func stringAttr(attributes map[string]any, key string) string {
	if attributes == nil {
		return ""
	}
	return fmt.Sprint(attributes[key])
}

// Grant 写入一条资源授权。
func (a *Authorizer) Grant(ctx context.Context, tenantID, subjectType, subjectID, resourceType, resourceID, action string) error {
	query := fmt.Sprintf(
		`INSERT INTO %sresource_grants
		(tenant_id,subject_type,subject_id,resource_type,resource_id,action)
		VALUES (?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE action=VALUES(action)`, a.prefix)
	if a.dialect == "postgres" || a.dialect == "sqlite" {
		query = fmt.Sprintf(
			`INSERT INTO %sresource_grants
			(tenant_id,subject_type,subject_id,resource_type,resource_id,action)
			VALUES (?,?,?,?,?,?)
			ON CONFLICT DO NOTHING`, a.prefix)
	}
	if a.dialect == "sqlserver" {
		query = fmt.Sprintf(
			`IF NOT EXISTS (SELECT 1 FROM %sresource_grants
			WHERE tenant_id=? AND subject_type=? AND subject_id=? AND resource_type=? AND resource_id=? AND action=?)
			INSERT INTO %sresource_grants
			(tenant_id,subject_type,subject_id,resource_type,resource_id,action)
			VALUES (?,?,?,?,?,?)`, a.prefix, a.prefix)
		args := []any{tenantID, subjectType, subjectID, resourceType, resourceID, action}
		args = append(args, args...)
		_, err := a.execContext(ctx, query, args...)
		return err
	}
	_, err := a.execContext(ctx, query,
		tenantID, subjectType, subjectID, resourceType, resourceID, action)
	return err
}

// Revoke 删除一条资源授权。
func (a *Authorizer) Revoke(ctx context.Context, tenantID, subjectType, subjectID, resourceType, resourceID, action string) error {
	_, err := a.execContext(ctx, fmt.Sprintf(
		`DELETE FROM %sresource_grants WHERE tenant_id=? AND subject_type=? AND subject_id=?
		AND resource_type=? AND resource_id=? AND action=?`, a.prefix),
		tenantID, subjectType, subjectID, resourceType, resourceID, action)
	return err
}

// List 列出授权。
func (a *Authorizer) List(ctx context.Context, tenantID string) ([]core.Grant, error) {
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT tenant_id,subject_type,subject_id,resource_type,resource_id,action
		FROM %sresource_grants WHERE tenant_id=?`, a.prefix), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []core.Grant
	for rows.Next() {
		var item core.Grant
		if err := rows.Scan(&item.TenantID, &item.SubjectType, &item.SubjectID, &item.ResourceType, &item.ResourceID, &item.Action); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// ListResources 基于资源授权表返回反向资源列表。
func (a *Authorizer) ListResources(ctx context.Context, subject core.Subject, action, resourceType string) ([]string, error) {
	cast := "CAST(role_id AS CHAR)"
	if a.dialect == "postgres" {
		cast = "CAST(role_id AS VARCHAR)"
	}
	if a.dialect == "sqlite" {
		cast = "CAST(role_id AS TEXT)"
	}
	if a.dialect == "sqlserver" {
		cast = "CAST(role_id AS VARCHAR(20))"
	}
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT DISTINCT resource_id FROM %sresource_grants
		WHERE tenant_id=? AND subject_type=? AND subject_id=? AND resource_type=? AND action IN (?, '*')
		UNION
		SELECT DISTINCT resource_id FROM %sresource_grants
		WHERE tenant_id=? AND subject_type='role' AND subject_id IN (
			SELECT `+cast+` FROM %ssubject_roles WHERE tenant_id=? AND subject_type=? AND subject_id=?
		) AND resource_type=? AND action IN (?, '*')`,
		a.prefix, a.prefix, a.prefix),
		subject.TenantID, subject.Type, subject.ID, resourceType, action,
		subject.TenantID, subject.TenantID, subject.Type, subject.ID, resourceType, action)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}
	return result, rows.Err()
}
