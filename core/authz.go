// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：core/authz.go
// +----------------------------------------------------------------------

package core

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrAuthorizationDenied      = errors.New("authz: denied")
	ErrAuthorizationUnavailable = errors.New("authz: unavailable")
	ErrTenantRequired           = errors.New("authz: tenant required")
	ErrTenantForbidden          = errors.New("authz: tenant forbidden")
	ErrPolicyInvalid            = errors.New("authz: invalid policy")
)

// Principal 是经过 Session/身份层验证的主体。
type Principal struct {
	SubjectID     string
	SubjectType   string
	HomeTenantID  string
	TenantIDs     []string
	PlatformAdmin bool
	Scopes        []string
	Attributes    map[string]any
}

// Subject 是权限请求中的主体。
type Subject struct {
	ID            string
	Type          string
	TenantID      string
	PlatformAdmin bool
	Scopes        []string
	Attributes    map[string]any
}

// Resource 是权限请求中的资源。
type Resource struct {
	Type       string
	ID         string
	TenantID   string
	Attributes map[string]any
}

// AuthzRequest 是一次授权请求。
type AuthzRequest struct {
	Subject  Subject
	Resource Resource
	Action   string
	Context  map[string]any
}

// AccessScope 是行级访问范围。
type AccessScope struct {
	TenantID    string
	OwnerIDs    []string
	ResourceIDs []string
	RowFilter   map[string]any
}

// FieldSet 是字段级读写白名单。
type FieldSet struct {
	Read  []string
	Write []string
}

// Decision 是授权结果；零值不是 allow。
type Decision struct {
	Allow         bool
	Reason        string
	PolicyVersion string
	Scope         AccessScope
	Fields        FieldSet
}

// Authorizer 是权限决策契约。
type Authorizer interface {
	Authorize(ctx context.Context, req AuthzRequest) (Decision, error)
	BatchAuthorize(ctx context.Context, reqs []AuthzRequest) ([]Decision, error)
}

// PolicyAdmin 是可选策略管理契约。
type PolicyAdmin interface {
	Grant(ctx context.Context, tenantID, subjectType, subjectID, resourceType, resourceID, action string) error
	Revoke(ctx context.Context, tenantID, subjectType, subjectID, resourceType, resourceID, action string) error
	List(ctx context.Context, tenantID string) ([]Grant, error)
}

// Grant 是一条资源授权。
type Grant struct {
	TenantID     string
	SubjectType  string
	SubjectID    string
	ResourceType string
	ResourceID   string
	Action       string
}

// ResourceLister 是可选的反向资源查询契约。
type ResourceLister interface {
	ListResources(ctx context.Context, subject Subject, action, resourceType string) ([]string, error)
}

// DecisionRecord 是审计记录。
type DecisionRecord struct {
	DecisionID    string
	RequestID     string
	SubjectID     string
	TenantID      string
	ResourceType  string
	ResourceID    string
	Action        string
	Allow         bool
	Reason        string
	PolicyVersion string
	SourceIP      string
}

// AuditSink 接收授权审计。
type AuditSink interface {
	Record(ctx context.Context, record DecisionRecord) error
}

// AuditPruner 可选：清理早于 before 的审计记录。
type AuditPruner interface {
	PruneAudit(ctx context.Context, before time.Time, limit int) (int64, error)
}

// AuthorizerFactory 工厂函数。
type AuthorizerFactory func(config map[string]any) (Authorizer, error)

var authorizerStore = make(map[string]AuthorizerFactory)

// RegisterAuthorizer 注册权限驱动；重名 panic，与 D-22 一致。
func RegisterAuthorizer(name string, factory AuthorizerFactory) {
	if _, exists := authorizerStore[name]; exists {
		panic(fmt.Sprintf("the Authorizer component %s already registered", name))
	}
	authorizerStore[name] = factory
}

// NewAuthorizer 按名称创建权限驱动。
func NewAuthorizer(name string, config map[string]any) (Authorizer, error) {
	factory, ok := authorizerStore[name]
	if !ok {
		return nil, fmt.Errorf("the Authorizer component %s not found", name)
	}
	return factory(config)
}
