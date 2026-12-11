// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/admin/handler.go
// +----------------------------------------------------------------------

package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Role 是角色管理记录。
type Role struct {
	ID       int64  `json:"id"`
	TenantID string `json:"tenant_id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
}

// Permission 是权限管理记录。
type Permission struct {
	ID           int64  `json:"id"`
	TenantID     string `json:"tenant_id"`
	ResourceType string `json:"resource_type"`
	Action       string `json:"action"`
	Effect       string `json:"effect"`
	Condition    string `json:"condition_json,omitempty"`
	Fields       string `json:"fields_json,omitempty"`
	Version      int64  `json:"version"`
}

// AuditRecord 是审计查询结果。
type AuditRecord struct {
	ID            int64  `json:"id"`
	DecisionID    string `json:"decision_id"`
	TenantID      string `json:"tenant_id"`
	SubjectID     string `json:"subject_id"`
	ResourceType  string `json:"resource_type"`
	ResourceID    string `json:"resource_id"`
	Action        string `json:"action"`
	Allow         bool   `json:"allow"`
	Reason        string `json:"reason"`
	PolicyVersion string `json:"policy_version"`
	CreatedAt     string `json:"created_at"`
}

// GrantRecord 是资源授权记录。
// Inheritance 是角色继承关系。
type Inheritance struct {
	ParentRoleID int64 `json:"parent_role_id"`
	ChildRoleID  int64 `json:"child_role_id"`
}

// Assignment 是主体与角色的绑定。
type Assignment struct {
	TenantID    string `json:"tenant_id"`
	SubjectType string `json:"subject_type"`
	SubjectID   string `json:"subject_id"`
	RoleID      int64  `json:"role_id"`
}

type GrantRecord struct {
	TenantID     string `json:"tenant_id"`
	SubjectType  string `json:"subject_type"`
	SubjectID    string `json:"subject_id"`
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
	Action       string `json:"action"`
}

// Store 是管理 API 需要的最小存储能力。
type Store interface {
	CreateRole(ctx context.Context, tenantID, code, name string) (int64, error)
	ListRoles(ctx context.Context, tenantID string) ([]Role, error)
	UpdateRole(ctx context.Context, tenantID, code, name string) error
	DeleteRole(ctx context.Context, tenantID, code string) error
	ListAudit(ctx context.Context, tenantID string, limit int) ([]AuditRecord, error)
	CreatePermission(ctx context.Context, permission Permission) (int64, error)
	UpdatePermission(ctx context.Context, permission Permission) error
	DeletePermission(ctx context.Context, tenantID string, id int64) error
	ListPermissions(ctx context.Context, tenantID string) ([]Permission, error)
	CreateGrant(ctx context.Context, grant GrantRecord) error
	ListGrants(ctx context.Context, tenantID string) ([]GrantRecord, error)
	CreateAssignment(ctx context.Context, assignment Assignment) error
	ListAssignments(ctx context.Context, tenantID string) ([]Assignment, error)
	CreateInheritance(ctx context.Context, tenantID string, parentRoleID, childRoleID int64) error
	DeleteInheritance(ctx context.Context, tenantID string, parentRoleID, childRoleID int64) error
	ListInheritance(ctx context.Context, tenantID string) ([]Inheritance, error)
}

// Handler 提供权限管理 API；调用方必须先做 PlatformAdmin/TenantAdmin 授权。
type Handler struct {
	store Store
}

func New(store Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.store == nil {
		http.Error(w, "authz admin: not configured", http.StatusServiceUnavailable)
		return
	}
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch {
	case path == "/roles" || strings.HasSuffix(path, "/roles"):
		h.roles(w, r)
	case path == "/permissions" || strings.HasSuffix(path, "/permissions"):
		h.permissions(w, r)
	case path == "/grants" || strings.HasSuffix(path, "/grants"):
		h.grants(w, r)
	case path == "/assignments" || strings.HasSuffix(path, "/assignments"):
		h.assignments(w, r)
	case path == "/audit" || strings.HasSuffix(path, "/audit"):
		h.audit(w, r)
	case path == "/inheritance" || strings.HasSuffix(path, "/inheritance"):
		h.inheritance(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) roles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		items, err := h.store.ListRoles(r.Context(), tenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var input struct {
			TenantID string `json:"tenant_id"`
			Code     string `json:"code"`
			Name     string `json:"name"`
		}
		if !decode(w, r, &input) {
			return
		}
		if input.TenantID == "" || input.Code == "" {
			http.Error(w, "tenant_id and code are required", http.StatusBadRequest)
			return
		}
		id, err := h.store.CreateRole(r.Context(), input.TenantID, input.Code, input.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	case http.MethodPut:
		var input struct {
			TenantID string `json:"tenant_id"`
			Code     string `json:"code"`
			Name     string `json:"name"`
		}
		if !decode(w, r, &input) {
			return
		}
		if input.TenantID == "" || input.Code == "" {
			http.Error(w, "tenant_id and code are required", http.StatusBadRequest)
			return
		}
		if err := h.store.UpdateRole(r.Context(), input.TenantID, input.Code, input.Name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case http.MethodDelete:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			http.Error(w, "code is required", http.StatusBadRequest)
			return
		}
		if err := h.store.DeleteRole(r.Context(), tenantID, code); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		w.Header().Set("Allow", "GET, POST, PUT, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) inheritance(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		items, err := h.store.ListInheritance(r.Context(), tenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var input struct {
			TenantID     string `json:"tenant_id"`
			ParentRoleID int64  `json:"parent_role_id"`
			ChildRoleID  int64  `json:"child_role_id"`
		}
		if !decode(w, r, &input) {
			return
		}
		if input.TenantID == "" || input.ParentRoleID <= 0 || input.ChildRoleID <= 0 {
			http.Error(w, "tenant_id, parent_role_id and child_role_id are required", http.StatusBadRequest)
			return
		}
		if err := h.store.CreateInheritance(r.Context(), input.TenantID, input.ParentRoleID, input.ChildRoleID); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
	case http.MethodDelete:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		parent, err := strconv.ParseInt(r.URL.Query().Get("parent_role_id"), 10, 64)
		if err != nil || parent <= 0 {
			http.Error(w, "parent_role_id is required", http.StatusBadRequest)
			return
		}
		child, err := strconv.ParseInt(r.URL.Query().Get("child_role_id"), 10, 64)
		if err != nil || child <= 0 {
			http.Error(w, "child_role_id is required", http.StatusBadRequest)
			return
		}
		if err := h.store.DeleteInheritance(r.Context(), tenantID, parent, child); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) audit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tenantID, err := tenantFromQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = parsed
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	items, err := h.store.ListAudit(r.Context(), tenantID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) permissions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		items, err := h.store.ListPermissions(r.Context(), tenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var input Permission
		if !decode(w, r, &input) {
			return
		}
		if input.TenantID == "" || input.ResourceType == "" || input.Action == "" {
			http.Error(w, "tenant_id, resource_type and action are required", http.StatusBadRequest)
			return
		}
		if input.Effect == "" {
			input.Effect = "allow"
		}
		id, err := h.store.CreatePermission(r.Context(), input)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	case http.MethodPut:
		var input Permission
		if !decode(w, r, &input) {
			return
		}
		if input.ID <= 0 || input.TenantID == "" || input.ResourceType == "" || input.Action == "" {
			http.Error(w, "id, tenant_id, resource_type and action are required", http.StatusBadRequest)
			return
		}
		if err := h.store.UpdatePermission(r.Context(), input); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case http.MethodDelete:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "id is required", http.StatusBadRequest)
			return
		}
		if err := h.store.DeletePermission(r.Context(), tenantID, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		w.Header().Set("Allow", "GET, POST, PUT, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) grants(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		items, err := h.store.ListGrants(r.Context(), tenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var input GrantRecord
		if !decode(w, r, &input) {
			return
		}
		if input.TenantID == "" || input.SubjectID == "" || input.ResourceID == "" || input.Action == "" {
			http.Error(w, "missing required grant fields", http.StatusBadRequest)
			return
		}
		if input.SubjectType == "" {
			input.SubjectType = "user"
		}
		if err := h.store.CreateGrant(r.Context(), input); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) assignments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tenantID, err := tenantFromQuery(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		items, err := h.store.ListAssignments(r.Context(), tenantID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var input Assignment
		if !decode(w, r, &input) {
			return
		}
		if input.TenantID == "" || input.SubjectID == "" || input.RoleID <= 0 {
			http.Error(w, "tenant_id, subject_id and role_id are required", http.StatusBadRequest)
			return
		}
		if input.SubjectType == "" {
			input.SubjectType = "user"
		}
		if err := h.store.CreateAssignment(r.Context(), input); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func tenantFromQuery(r *http.Request) (string, error) {
	tenantID := strings.TrimSpace(r.URL.Query().Get("tenant_id"))
	if tenantID == "" {
		return "", errors.New("tenant_id is required")
	}
	return tenantID, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
