// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/mysql/admin.go
// +----------------------------------------------------------------------

package mysql

import (
	"context"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/v8/internal/authz/admin"
)

var _ admin.Store = (*Authorizer)(nil)

func (a *Authorizer) insertID(ctx context.Context, query string, args ...any) (int64, error) {
	if a.dialect == "postgres" {
		var id int64
		if err := a.queryRowContext(ctx, query+" RETURNING id", args...).Scan(&id); err != nil {
			return 0, err
		}
		return id, nil
	}
	if a.dialect == "sqlserver" {
		index := strings.Index(strings.ToUpper(query), "VALUES")
		if index < 0 {
			return 0, fmt.Errorf("authz sqlserver: INSERT without VALUES")
		}
		query = query[:index] + "OUTPUT INSERTED.id " + query[index:]
		var id int64
		if err := a.queryRowContext(ctx, query, args...).Scan(&id); err != nil {
			return 0, err
		}
		return id, nil
	}
	result, err := a.execContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (a *Authorizer) CreateRole(ctx context.Context, tenantID, code, name string) (int64, error) {
	id, err := a.insertID(ctx, fmt.Sprintf(
		`INSERT INTO %sroles (tenant_id,code,name) VALUES (?,?,?)`, a.prefix),
		tenantID, code, name)
	if err != nil {
		return 0, fmt.Errorf("authz: create role: %w", err)
	}
	return id, nil
}

func (a *Authorizer) ListRoles(ctx context.Context, tenantID string) ([]admin.Role, error) {
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT id,tenant_id,code,name FROM %sroles WHERE tenant_id=? ORDER BY id`, a.prefix), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []admin.Role
	for rows.Next() {
		var item admin.Role
		if err := rows.Scan(&item.ID, &item.TenantID, &item.Code, &item.Name); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (a *Authorizer) UpdateRole(ctx context.Context, tenantID, code, name string) error {
	_, err := a.execContext(ctx, fmt.Sprintf(
		`UPDATE %sroles SET name=? WHERE tenant_id=? AND code=?`, a.prefix), name, tenantID, code)
	return err
}

func (a *Authorizer) DeleteRole(ctx context.Context, tenantID, code string) error {
	_, err := a.execContext(ctx, fmt.Sprintf(
		`DELETE FROM %sroles WHERE tenant_id=? AND code=?`, a.prefix), tenantID, code)
	return err
}

func (a *Authorizer) ListAudit(ctx context.Context, tenantID string, limit int) ([]admin.AuditRecord, error) {
	dateExpr := `DATE_FORMAT(created_at, '%%Y-%%m-%%dT%%H:%%i:%%sZ')`
	if a.dialect == "postgres" {
		dateExpr = `to_char(created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`
	}
	if a.dialect == "sqlite" {
		dateExpr = `strftime('%%Y-%%m-%%dT%%H:%%M:%%SZ', created_at)`
	}
	if a.dialect == "sqlserver" {
		dateExpr = `CONVERT(VARCHAR(19), created_at, 126) + 'Z'`
	}
	limitClause := "LIMIT ?"
	if a.dialect == "sqlserver" {
		limitClause = "OFFSET 0 ROWS FETCH NEXT ? ROWS ONLY"
	}
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT id,decision_id,tenant_id,subject_id,resource_type,resource_id,action,allow_flag,reason,policy_version,
		`+dateExpr+`
		FROM %saudit_log WHERE tenant_id=? ORDER BY id DESC `+limitClause, a.prefix), tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []admin.AuditRecord
	for rows.Next() {
		var item admin.AuditRecord
		if err := rows.Scan(&item.ID, &item.DecisionID, &item.TenantID, &item.SubjectID,
			&item.ResourceType, &item.ResourceID, &item.Action, &item.Allow,
			&item.Reason, &item.PolicyVersion, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (a *Authorizer) CreatePermission(ctx context.Context, permission admin.Permission) (int64, error) {
	if permission.Effect == "" {
		permission.Effect = "allow"
	}
	if permission.Version <= 0 {
		permission.Version = 1
	}
	id, err := a.insertID(ctx, fmt.Sprintf(
		`INSERT INTO %spermissions
		(tenant_id,resource_type,action,effect,condition_json,fields_json,version)
		VALUES (?,?,?,?,?,?,?)`, a.prefix),
		permission.TenantID, permission.ResourceType, permission.Action, permission.Effect,
		permission.Condition, permission.Fields, permission.Version)
	if err != nil {
		return 0, fmt.Errorf("authz: create permission: %w", err)
	}
	return id, nil
}

func (a *Authorizer) UpdatePermission(ctx context.Context, permission admin.Permission) error {
	if permission.Effect == "" {
		permission.Effect = "allow"
	}
	_, err := a.execContext(ctx, fmt.Sprintf(
		`UPDATE %spermissions SET resource_type=?,action=?,effect=?,condition_json=?,fields_json=?,version=version+1
		WHERE tenant_id=? AND id=?`, a.prefix),
		permission.ResourceType, permission.Action, permission.Effect,
		permission.Condition, permission.Fields, permission.TenantID, permission.ID)
	return err
}

func (a *Authorizer) DeletePermission(ctx context.Context, tenantID string, id int64) error {
	_, err := a.execContext(ctx, fmt.Sprintf(
		`DELETE FROM %spermissions WHERE tenant_id=? AND id=?`, a.prefix), tenantID, id)
	return err
}

func (a *Authorizer) ListPermissions(ctx context.Context, tenantID string) ([]admin.Permission, error) {
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT id,tenant_id,resource_type,action,effect,COALESCE(condition_json,''),COALESCE(fields_json,''),version
		FROM %spermissions WHERE tenant_id=? ORDER BY id`, a.prefix), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []admin.Permission
	for rows.Next() {
		var item admin.Permission
		if err := rows.Scan(&item.ID, &item.TenantID, &item.ResourceType, &item.Action,
			&item.Effect, &item.Condition, &item.Fields, &item.Version); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (a *Authorizer) CreateGrant(ctx context.Context, grant admin.GrantRecord) error {
	return a.Grant(ctx, grant.TenantID, grant.SubjectType, grant.SubjectID,
		grant.ResourceType, grant.ResourceID, grant.Action)
}

func (a *Authorizer) CreateAssignment(ctx context.Context, assignment admin.Assignment) error {
	query := fmt.Sprintf(
		`INSERT INTO %ssubject_roles (tenant_id,subject_type,subject_id,role_id) VALUES (?,?,?,?)
		ON DUPLICATE KEY UPDATE role_id=VALUES(role_id)`, a.prefix)
	if a.dialect == "postgres" || a.dialect == "sqlite" {
		query = fmt.Sprintf(
			`INSERT INTO %ssubject_roles (tenant_id,subject_type,subject_id,role_id) VALUES (?,?,?,?)
			ON CONFLICT DO NOTHING`, a.prefix)
	}
	if a.dialect == "sqlserver" {
		query = fmt.Sprintf(
			`IF NOT EXISTS (SELECT 1 FROM %ssubject_roles WHERE tenant_id=? AND subject_type=? AND subject_id=? AND role_id=?)
			INSERT INTO %ssubject_roles (tenant_id,subject_type,subject_id,role_id) VALUES (?,?,?,?)`,
			a.prefix, a.prefix)
		args := []any{assignment.TenantID, assignment.SubjectType, assignment.SubjectID, assignment.RoleID}
		args = append(args, args...)
		_, err := a.execContext(ctx, query, args...)
		return err
	}
	_, err := a.execContext(ctx, query,
		assignment.TenantID, assignment.SubjectType, assignment.SubjectID, assignment.RoleID)
	return err
}

func (a *Authorizer) ListAssignments(ctx context.Context, tenantID string) ([]admin.Assignment, error) {
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT tenant_id,subject_type,subject_id,role_id FROM %ssubject_roles WHERE tenant_id=?`, a.prefix), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []admin.Assignment
	for rows.Next() {
		var item admin.Assignment
		if err := rows.Scan(&item.TenantID, &item.SubjectType, &item.SubjectID, &item.RoleID); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (a *Authorizer) CreateInheritance(ctx context.Context, tenantID string, parentRoleID, childRoleID int64) error {
	if parentRoleID == childRoleID {
		return fmt.Errorf("authz mysql: role cannot inherit itself")
	}
	query := fmt.Sprintf(
		`INSERT IGNORE INTO %srole_inheritance (parent_role_id,child_role_id)
		SELECT p.id,c.id FROM %sroles p JOIN %sroles c ON c.tenant_id=p.tenant_id
		WHERE p.tenant_id=? AND p.id=? AND c.id=?`, a.prefix, a.prefix, a.prefix)
	if a.dialect == "postgres" || a.dialect == "sqlite" {
		query = fmt.Sprintf(
			`INSERT INTO %srole_inheritance (parent_role_id,child_role_id)
			SELECT p.id,c.id FROM %sroles p JOIN %sroles c ON c.tenant_id=p.tenant_id
			WHERE p.tenant_id=? AND p.id=? AND c.id=? ON CONFLICT DO NOTHING`, a.prefix, a.prefix, a.prefix)
	}
	if a.dialect == "sqlserver" {
		query = fmt.Sprintf(
			`IF NOT EXISTS (SELECT 1 FROM %srole_inheritance WHERE parent_role_id=? AND child_role_id=?)
			INSERT INTO %srole_inheritance (parent_role_id,child_role_id)
			SELECT p.id,c.id FROM %sroles p JOIN %sroles c ON c.tenant_id=p.tenant_id
			WHERE p.tenant_id=? AND p.id=? AND c.id=?`,
			a.prefix, a.prefix, a.prefix, a.prefix)
		args := []any{parentRoleID, childRoleID, tenantID, parentRoleID, childRoleID}
		result, err := a.execContext(ctx, query, args...)
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("authz sqlserver: inheritance parent/child not found in tenant")
		}
		return nil
	}
	result, err := a.execContext(ctx, query, tenantID, parentRoleID, childRoleID)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("authz mysql: inheritance parent/child not found in tenant")
	}
	return nil
}

func (a *Authorizer) DeleteInheritance(ctx context.Context, tenantID string, parentRoleID, childRoleID int64) error {
	query := fmt.Sprintf(
		`DELETE ri FROM %srole_inheritance ri
		JOIN %sroles p ON p.id=ri.parent_role_id
		JOIN %sroles c ON c.id=ri.child_role_id
		WHERE p.tenant_id=? AND c.tenant_id=? AND ri.parent_role_id=? AND ri.child_role_id=?`,
		a.prefix, a.prefix, a.prefix)
	if a.dialect == "postgres" {
		query = fmt.Sprintf(
			`DELETE FROM %srole_inheritance ri
			USING %sroles p, %sroles c
			WHERE p.id=ri.parent_role_id AND c.id=ri.child_role_id
			AND p.tenant_id=? AND c.tenant_id=? AND ri.parent_role_id=? AND ri.child_role_id=?`,
			a.prefix, a.prefix, a.prefix)
	}
	args := []any{tenantID, tenantID, parentRoleID, childRoleID}
	if a.dialect == "sqlite" {
		query = fmt.Sprintf(
			`DELETE FROM %srole_inheritance
			WHERE parent_role_id=? AND child_role_id=?
			AND EXISTS (SELECT 1 FROM %sroles p WHERE p.id=? AND p.tenant_id=?)
			AND EXISTS (SELECT 1 FROM %sroles c WHERE c.id=? AND c.tenant_id=?)`,
			a.prefix, a.prefix, a.prefix)
		args = []any{parentRoleID, childRoleID, parentRoleID, tenantID, childRoleID, tenantID}
	}
	if a.dialect == "sqlserver" {
		query = fmt.Sprintf(
			`DELETE ri FROM %srole_inheritance ri
			JOIN %sroles p ON p.id=ri.parent_role_id
			JOIN %sroles c ON c.id=ri.child_role_id
			WHERE p.tenant_id=? AND c.tenant_id=? AND ri.parent_role_id=? AND ri.child_role_id=?`,
			a.prefix, a.prefix, a.prefix)
	}
	_, err := a.execContext(ctx, query, args...)
	return err
}

func (a *Authorizer) ListInheritance(ctx context.Context, tenantID string) ([]admin.Inheritance, error) {
	rows, err := a.queryContext(ctx, fmt.Sprintf(
		`SELECT ri.parent_role_id,ri.child_role_id FROM %srole_inheritance ri
		JOIN %sroles p ON p.id=ri.parent_role_id
		JOIN %sroles c ON c.id=ri.child_role_id
		WHERE p.tenant_id=? AND c.tenant_id=?`, a.prefix, a.prefix, a.prefix), tenantID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []admin.Inheritance
	for rows.Next() {
		var item admin.Inheritance
		if err := rows.Scan(&item.ParentRoleID, &item.ChildRoleID); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (a *Authorizer) ListGrants(ctx context.Context, tenantID string) ([]admin.GrantRecord, error) {
	grants, err := a.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	result := make([]admin.GrantRecord, 0, len(grants))
	for _, item := range grants {
		result = append(result, admin.GrantRecord{
			TenantID: item.TenantID, SubjectType: item.SubjectType, SubjectID: item.SubjectID,
			ResourceType: item.ResourceType, ResourceID: item.ResourceID, Action: item.Action,
		})
	}
	return result, nil
}
