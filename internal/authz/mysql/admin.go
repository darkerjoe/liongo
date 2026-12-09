package mysql

import (
	"context"
	"fmt"

	"github.com/darkerjoe/liongo/internal/authz/admin"
)

var _ admin.Store = (*Authorizer)(nil)

func (a *Authorizer) CreateRole(ctx context.Context, tenantID, code, name string) (int64, error) {
	result, err := a.db.DB().ExecContext(ctx, fmt.Sprintf(
		`INSERT INTO %sroles (tenant_id,code,name) VALUES (?,?,?)`, a.prefix),
		tenantID, code, name)
	if err != nil {
		return 0, fmt.Errorf("authz mysql: create role: %w", err)
	}
	return result.LastInsertId()
}

func (a *Authorizer) ListRoles(ctx context.Context, tenantID string) ([]admin.Role, error) {
	rows, err := a.db.DB().QueryContext(ctx, fmt.Sprintf(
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

func (a *Authorizer) CreatePermission(ctx context.Context, permission admin.Permission) (int64, error) {
	if permission.Effect == "" {
		permission.Effect = "allow"
	}
	if permission.Version <= 0 {
		permission.Version = 1
	}
	result, err := a.db.DB().ExecContext(ctx, fmt.Sprintf(
		`INSERT INTO %spermissions
		(tenant_id,resource_type,action,effect,condition_json,fields_json,version)
		VALUES (?,?,?,?,?,?,?)`, a.prefix),
		permission.TenantID, permission.ResourceType, permission.Action, permission.Effect,
		permission.Condition, permission.Fields, permission.Version)
	if err != nil {
		return 0, fmt.Errorf("authz mysql: create permission: %w", err)
	}
	return result.LastInsertId()
}

func (a *Authorizer) ListPermissions(ctx context.Context, tenantID string) ([]admin.Permission, error) {
	rows, err := a.db.DB().QueryContext(ctx, fmt.Sprintf(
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
	_, err := a.db.DB().ExecContext(ctx, fmt.Sprintf(
		`INSERT INTO %ssubject_roles (tenant_id,subject_type,subject_id,role_id) VALUES (?,?,?,?)
		ON DUPLICATE KEY UPDATE role_id=VALUES(role_id)`, a.prefix),
		assignment.TenantID, assignment.SubjectType, assignment.SubjectID, assignment.RoleID)
	return err
}

func (a *Authorizer) ListAssignments(ctx context.Context, tenantID string) ([]admin.Assignment, error) {
	rows, err := a.db.DB().QueryContext(ctx, fmt.Sprintf(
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
