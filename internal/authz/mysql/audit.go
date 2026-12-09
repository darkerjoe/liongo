package mysql

import (
	"context"
	"fmt"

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

var _ core.AuditSink = (*AuditSink)(nil)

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
