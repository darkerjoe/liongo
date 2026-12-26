// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Generic projection maintenance authorizer and audit contracts
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var (
	// ErrAdminUnauthorized means the admin request has no valid credentials.
	ErrAdminUnauthorized = errors.New("projection: admin unauthorized")
	// ErrAdminForbidden means the authenticated admin lacks permission.
	ErrAdminForbidden = errors.New("projection: admin forbidden")
)

// AdminIdentity is the authenticated caller recorded on maintenance requests.
type AdminIdentity struct {
	SubjectID   string   `json:"subject_id,omitempty"`
	SubjectType string   `json:"subject_type,omitempty"`
	ClientID    string   `json:"client_id,omitempty"`
	TenantID    string   `json:"tenant_id,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
}

// AdminAuthorizer verifies a maintenance request. Returning
// ErrAdminUnauthorized maps to 401; ErrAdminForbidden maps to 403.
type AdminAuthorizer interface {
	AuthorizeAdmin(ctx context.Context, r *http.Request) (AdminIdentity, error)
}

// AdminAuthorizerFunc adapts a function to AdminAuthorizer.
type AdminAuthorizerFunc func(ctx context.Context, r *http.Request) (AdminIdentity, error)

func (f AdminAuthorizerFunc) AuthorizeAdmin(ctx context.Context, r *http.Request) (AdminIdentity, error) {
	return f(ctx, r)
}

// MaintenanceEvent describes one rebuild/replay attempt for audit.
type MaintenanceEvent struct {
	Action     string        `json:"action"`
	Projection string        `json:"projection"`
	Identity   AdminIdentity `json:"identity"`
	Success    bool          `json:"success"`
	Error      string        `json:"error,omitempty"`
	RequestID  string        `json:"request_id,omitempty"`
	RemoteAddr string        `json:"remote_addr,omitempty"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// MaintenanceAuditor records maintenance operations. A non-nil error from the
// auditor fails the maintenance request so callers cannot silently bypass the
// audit trail.
type MaintenanceAuditor interface {
	RecordMaintenance(ctx context.Context, event MaintenanceEvent) error
}

// MaintenanceAuditorFunc adapts a function to MaintenanceAuditor.
type MaintenanceAuditorFunc func(ctx context.Context, event MaintenanceEvent) error

func (f MaintenanceAuditorFunc) RecordMaintenance(ctx context.Context, event MaintenanceEvent) error {
	return f(ctx, event)
}
