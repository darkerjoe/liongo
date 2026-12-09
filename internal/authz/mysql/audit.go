package mysql

import (
	"context"
	"fmt"
	"time"

	"github.com/darkerjoe/liongo/core"
)

// AuditSink 将授权决策写入 authz_audit_log。
type AuditSink struct {
	db     core.Db
	prefix string
}

func NewAuditSink(db core.Db, prefix string) (*AuditSink, error) {
	if db == nil {
		return nil, fmt.Errorf("authz mysql: audit database is required")
	}
	if prefix == "" {
		prefix = "authz_"
	}
	if !validPrefix(prefix) {
		return nil, fmt.Errorf("authz mysql: invalid audit prefix %q", prefix)
	}
	return &AuditSink{db: db, prefix: prefix}, nil
}

var (
	_ core.AuditSink   = (*AuditSink)(nil)
	_ core.AuditPruner = (*Authorizer)(nil)
)

func (s *AuditSink) Record(ctx context.Context, record core.DecisionRecord) error {
	_, err := s.db.DB().ExecContext(ctx, fmt.Sprintf(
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
	result, err := a.db.DB().ExecContext(ctx, fmt.Sprintf(
		`DELETE FROM %saudit_log WHERE created_at < ? LIMIT ?`, a.prefix),
		before, limit)
	if err != nil {
		return 0, fmt.Errorf("authz mysql: prune audit: %w", err)
	}
	return result.RowsAffected()
}
