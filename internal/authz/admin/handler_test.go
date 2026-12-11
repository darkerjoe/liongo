// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：handler_test.go
// +----------------------------------------------------------------------

package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeStore struct {
	roles       []Role
	permissions []Permission
	grants      []GrantRecord
}

func (s *fakeStore) CreateRole(ctx context.Context, tenantID, code, name string) (int64, error) {
	s.roles = append(s.roles, Role{ID: int64(len(s.roles) + 1), TenantID: tenantID, Code: code, Name: name})
	return int64(len(s.roles)), nil
}
func (s *fakeStore) ListRoles(ctx context.Context, tenantID string) ([]Role, error) {
	return s.roles, nil
}
func (s *fakeStore) UpdateRole(ctx context.Context, tenantID, code, name string) error {
	for i := range s.roles {
		if s.roles[i].TenantID == tenantID && s.roles[i].Code == code {
			s.roles[i].Name = name
		}
	}
	return nil
}
func (s *fakeStore) DeleteRole(ctx context.Context, tenantID, code string) error {
	return nil
}
func (s *fakeStore) ListAudit(ctx context.Context, tenantID string, limit int) ([]AuditRecord, error) {
	return nil, nil
}
func (s *fakeStore) CreatePermission(ctx context.Context, permission Permission) (int64, error) {
	s.permissions = append(s.permissions, permission)
	return int64(len(s.permissions)), nil
}
func (s *fakeStore) UpdatePermission(ctx context.Context, permission Permission) error {
	return nil
}
func (s *fakeStore) DeletePermission(ctx context.Context, tenantID string, id int64) error {
	return nil
}
func (s *fakeStore) ListPermissions(ctx context.Context, tenantID string) ([]Permission, error) {
	return s.permissions, nil
}
func (s *fakeStore) CreateGrant(ctx context.Context, grant GrantRecord) error {
	s.grants = append(s.grants, grant)
	return nil
}
func (s *fakeStore) ListGrants(ctx context.Context, tenantID string) ([]GrantRecord, error) {
	return s.grants, nil
}
func (s *fakeStore) CreateAssignment(ctx context.Context, assignment Assignment) error {
	return nil
}
func (s *fakeStore) ListAssignments(ctx context.Context, tenantID string) ([]Assignment, error) {
	return nil, nil
}
func (s *fakeStore) CreateInheritance(ctx context.Context, tenantID string, parentRoleID, childRoleID int64) error {
	return nil
}
func (s *fakeStore) DeleteInheritance(ctx context.Context, tenantID string, parentRoleID, childRoleID int64) error {
	return nil
}
func (s *fakeStore) ListInheritance(ctx context.Context, tenantID string) ([]Inheritance, error) {
	return nil, nil
}

func TestAdminHandler(t *testing.T) {
	store := &fakeStore{}
	handler := New(store)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/roles", bytes.NewBufferString(`{"tenant_id":"t1","code":"admin","name":"Admin"}`))
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body)
	}
	var created map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created["id"] == nil {
		t.Fatalf("response=%v", created)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/roles?tenant_id=t1", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/grants", bytes.NewBufferString(`{"tenant_id":"t1","subject_id":"u1","resource_id":"a1","action":"read"}`))
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body)
	}

	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPut, "/permissions", bytes.NewBufferString(`{"id":1,"tenant_id":"t1","resource_type":"task","action":"read","effect":"allow"}`))
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("update permission status=%d body=%s", recorder.Code, recorder.Body)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/permissions?tenant_id=t1&id=1", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("delete permission status=%d", recorder.Code)
	}
}

func TestAdminHandlerRejectsInvalidJSON(t *testing.T) {
	handler := New(&fakeStore{})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/roles", bytes.NewBufferString(`{`)))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", recorder.Code)
	}
}
