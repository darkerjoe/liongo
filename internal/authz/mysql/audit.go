// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/mysql/audit.go
// +----------------------------------------------------------------------

package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dbkit"
)

// AuditSink 将授权决策写入 authz_audit_log。
type AuditSink struct {
	db      core.Db
	prefix  string
	dialect string
}

func NewAuditSink(db core.Db, prefix string) (*AuditSink, error) {
	return newAuditSink(db, prefix, "mysql")
}

func newAuditSink(db core.Db, prefix, dialect string) (*AuditSink, error) {
	if db == nil {
		return nil, fmt.Errorf("authz: audit database is required")
	}
	if prefix == "" {
		prefix = "authz_"
	}
	if !validPrefix(prefix) {
		return nil, fmt.Errorf("authz: invalid audit prefix %q", prefix)
	}
	return &AuditSink{db: db, prefix: prefix, dialect: dialect}, nil
}

var (
	_ core.AuditSink   = (*AuditSink)(nil)
	_ core.AuditPruner = (*Authorizer)(nil)
)

func (s *AuditSink) bind(query string) string {
	switch s.dialect {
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

func (s *AuditSink) execContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.db.DB().ExecContext(ctx, s.bind(query), args...)
}

func (s *AuditSink) Record(ctx context.Context, record core.DecisionRecord) error {
	_, err := s.execContext(ctx, fmt.Sprintf(
		`INSERT INTO %saudit_log
		(decision_id,request_id,tenant_id,subject_id,resource_type,resource_id,action,allow_flag,reason,policy_version)
		VALUES (?,?,?,?,?,?,?,?,?,?)`, s.prefix),
		record.DecisionID, record.RequestID, record.TenantID, record.SubjectID,
		record.ResourceType, record.ResourceID, record.Action, record.Allow,
		record.Reason, record.PolicyVersion)
	if err != nil {
		return fmt.Errorf("authz mysql: audit: %w", err)
	}
	return nil
}

// PruneAudit 删除早于 before 的审计记录，limit<=0 时默认 1000。
func (a *Authorizer) PruneAudit(ctx context.Context, before time.Time, limit int) (int64, error) {
	if before.IsZero() {
		return 0, fmt.Errorf("authz mysql: prune before is required")
	}
	if limit <= 0 {
		limit = 1000
	}
	if limit > 10000 {
		limit = 10000
	}
	query := fmt.Sprintf(`DELETE FROM %saudit_log WHERE created_at < ? LIMIT ?`, a.prefix)
	if a.dialect == "postgres" || a.dialect == "sqlite" {
		query = fmt.Sprintf(
			`DELETE FROM %saudit_log WHERE id IN (
				SELECT id FROM %saudit_log WHERE created_at < ? ORDER BY id LIMIT ?
			)`, a.prefix, a.prefix)
	}
	args := []any{before, limit}
	if a.dialect == "sqlserver" {
		query = fmt.Sprintf(`DELETE TOP (?) FROM %saudit_log WHERE created_at < ?`, a.prefix)
		args = []any{limit, before}
	}
	result, err := a.execContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("authz mysql: prune audit: %w", err)
	}
	return result.RowsAffected()
}
