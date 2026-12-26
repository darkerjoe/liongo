// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Generic operational administration contracts
// +----------------------------------------------------------------------
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

var (
	// ErrUnauthorized means the request has no valid admin credentials.
	ErrUnauthorized = errors.New("admin: unauthorized")
	// ErrForbidden means the authenticated caller lacks admin permission.
	ErrForbidden = errors.New("admin: forbidden")
	// ErrUnknownComponent means no component is registered for the key.
	ErrUnknownComponent = errors.New("admin: unknown component")
	// ErrUnknownAction means no action is registered for the component.
	ErrUnknownAction = errors.New("admin: unknown action")
	// ErrOperationNotFound means the operation id is unknown.
	ErrOperationNotFound = errors.New("admin: operation not found")
)

// Identity is the authenticated caller for an admin operation.
type Identity struct {
	SubjectID   string   `json:"subject_id,omitempty"`
	SubjectType string   `json:"subject_type,omitempty"`
	ClientID    string   `json:"client_id,omitempty"`
	TenantID    string   `json:"tenant_id,omitempty"`
	Scopes      []string `json:"scopes,omitempty"`
}

// Authorizer verifies admin API requests. ErrUnauthorized maps to 401 and
// ErrForbidden maps to 403.
type Authorizer interface {
	AuthorizeAdmin(ctx context.Context, r *http.Request) (Identity, error)
}

// AuthorizerFunc adapts a function to Authorizer.
type AuthorizerFunc func(ctx context.Context, r *http.Request) (Identity, error)

func (f AuthorizerFunc) AuthorizeAdmin(ctx context.Context, r *http.Request) (Identity, error) {
	return f(ctx, r)
}

// AuditEvent is the transport-neutral audit record emitted for admin actions.
type AuditEvent struct {
	APIVersion  string         `json:"api_version,omitempty"`
	Component   string         `json:"component,omitempty"`
	Name        string         `json:"name,omitempty"`
	Projection  string         `json:"projection,omitempty"` // legacy projection alias
	Action      string         `json:"action"`
	Target      string         `json:"target,omitempty"`
	Identity    Identity       `json:"identity"`
	Result      string         `json:"result"`
	Success     bool           `json:"success"`
	Error       string         `json:"error,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	OperationID string         `json:"operation_id,omitempty"`
	RemoteAddr  string         `json:"remote_addr,omitempty"`
	OccurredAt  time.Time      `json:"occurred_at"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// Auditor receives admin operation audit events. Implementations may write to
// LionIAM, a dedicated audit service, a project audit store, or a log.
type Auditor interface {
	Record(ctx context.Context, event AuditEvent) error
}

// AuditorFunc adapts a function to Auditor.
type AuditorFunc func(ctx context.Context, event AuditEvent) error

func (f AuditorFunc) Record(ctx context.Context, event AuditEvent) error {
	return f(ctx, event)
}

// Health is a component health snapshot.
type Health struct {
	Status string        `json:"status"`
	Checks []HealthCheck `json:"checks,omitempty"`
}

// HealthCheck is one health check result.
type HealthCheck struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// Health status constants.
const (
	HealthHealthy   = "healthy"
	HealthDegraded  = "degraded"
	HealthUnhealthy = "unhealthy"
	HealthUnknown   = "unknown"
)

// ComponentStatus is the standard status envelope for one component.
type ComponentStatus struct {
	APIVersion string    `json:"api_version"`
	Component  string    `json:"component"`
	Name       string    `json:"name"`
	ObservedAt time.Time `json:"observed_at"`
	State      string    `json:"state,omitempty"`
	Data       any       `json:"data,omitempty"`
}

// Component describes a management component and its read-only introspection.
type Component struct {
	Kind        string
	Name        string
	Description string
	Health      func(ctx context.Context) Health
	Status      func(ctx context.Context) (any, error)
}

// ActionRequest is passed to a registered action handler.
type ActionRequest struct {
	ComponentKind string         `json:"component_kind"`
	ComponentName string         `json:"component_name"`
	Action        string         `json:"action"`
	Identity      Identity       `json:"identity"`
	RequestID     string         `json:"request_id,omitempty"`
	OperationID   string         `json:"operation_id,omitempty"`
	Params        map[string]any `json:"params,omitempty"`
}

// Action is a management write operation explicitly registered by a component.
type Action struct {
	ComponentKind string
	ComponentName string
	Name          string
	Description   string
	ParamsSchema  json.RawMessage
	Run           func(ctx context.Context, request ActionRequest) (any, error)
}

// OperationState is the lifecycle state of an async operation.
type OperationState string

const (
	OperationQueued      OperationState = "queued"
	OperationRunning     OperationState = "running"
	OperationSucceeded   OperationState = "succeeded"
	OperationFailed      OperationState = "failed"
	OperationAuditFailed OperationState = "audit_failed"
)

// Operation is the standard async action response and status record.
type Operation struct {
	ID         string         `json:"id"`
	Component  string         `json:"component"`
	Name       string         `json:"name"`
	Action     string         `json:"action"`
	RequestID  string         `json:"request_id,omitempty"`
	State      OperationState `json:"state"`
	Result     any            `json:"result,omitempty"`
	Error      string         `json:"error,omitempty"`
	StartedAt  time.Time      `json:"started_at"`
	FinishedAt *time.Time     `json:"finished_at,omitempty"`
	Identity   Identity       `json:"identity,omitempty"`
}

// OperationStore persists operation snapshots. The default implementation is
// in-memory; projects can supply a durable store.
type OperationStore interface {
	Put(ctx context.Context, operation Operation) error
	Get(ctx context.Context, id string) (Operation, error)
}
