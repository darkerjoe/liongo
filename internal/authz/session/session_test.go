// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：session_test.go
// +----------------------------------------------------------------------

package session

import (
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type fakeSession struct{ values map[string]any }

func (s fakeSession) Id() string                 { return "s1" }
func (s fakeSession) Get(key string) (any, bool) { value, ok := s.values[key]; return value, ok }
func (s fakeSession) Set(key string, val any)    { s.values[key] = val }
func (s fakeSession) Del(key string)             { delete(s.values, key) }
func (s fakeSession) Clear()                     {}
func (s fakeSession) Regenerate() error          { return nil }
func (s fakeSession) Save() error                { return nil }
func (s fakeSession) Destroy() error             { return nil }

func TestLoadPrincipal(t *testing.T) {
	session := fakeSession{values: map[string]any{
		"authz.subject_id":     "u1",
		"authz.tenant_id":      "t1",
		"authz.tenant_ids":     []string{"t1", "t2"},
		"authz.platform_admin": true,
		"authz.attributes":     map[string]any{"department_id": "d1"},
	}}
	principal, err := Load(session, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if principal.SubjectID != "u1" || principal.HomeTenantID != "t1" || !principal.PlatformAdmin || len(principal.TenantIDs) != 2 {
		t.Fatalf("principal = %+v", principal)
	}
}

func TestLoadRequiresSubject(t *testing.T) {
	if _, err := Load(fakeSession{values: map[string]any{}}, Config{}); err == nil {
		t.Fatal("expected error")
	}
}

var _ core.Session = fakeSession{}
