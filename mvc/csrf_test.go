// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC CSRF protection tests
// +----------------------------------------------------------------------
package mvc_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/mvc"
)

type fakeSession struct {
	values map[string]any
	id     string
}

func (s *fakeSession) Id() string                 { return s.id }
func (s *fakeSession) Get(key string) (any, bool) { value, ok := s.values[key]; return value, ok }
func (s *fakeSession) Set(key string, value any) {
	if s.values == nil {
		s.values = map[string]any{}
	}
	s.values[key] = value
}
func (s *fakeSession) Del(key string)    { delete(s.values, key) }
func (s *fakeSession) Clear()            { s.values = map[string]any{} }
func (s *fakeSession) Regenerate() error { s.id = s.id + "-new"; return nil }
func (s *fakeSession) Save() error       { return nil }
func (s *fakeSession) Destroy() error    { s.values = nil; return nil }

func TestCSRFProtection(t *testing.T) {
	csrf := mvc.NewCSRFProtection()
	session := &fakeSession{id: "s1", values: map[string]any{}}
	req := httptest.NewRequest(http.MethodGet, "/en/order/list", nil)
	ctx := bindContext(t, req)
	ctx.Session = session
	token, err := csrf.Token(ctx)
	if err != nil || token == "" {
		t.Fatalf("token=%q err=%v", token, err)
	}
	again, err := csrf.Token(ctx)
	if err != nil || again != token {
		t.Fatalf("token did not persist: %q vs %q", again, token)
	}

	getCtx := bindContext(t, httptest.NewRequest(http.MethodGet, "/en/order/list", nil))
	getCtx.Session = session
	if err := csrf.Verify(getCtx); err != nil {
		t.Fatalf("safe method must be ignored: %v", err)
	}

	post := httptest.NewRequest(http.MethodPost, "/en/order/submit", nil)
	post.Header.Set("X-CSRF-Token", token)
	postCtx := bindContext(t, post)
	postCtx.Session = session
	if err := csrf.Verify(postCtx); err != nil {
		t.Fatalf("valid csrf: %v", err)
	}

	bad := httptest.NewRequest(http.MethodPost, "/en/order/submit", nil)
	bad.Header.Set("X-CSRF-Token", "wrong")
	badCtx := bindContext(t, bad)
	badCtx.Session = session
	if err := csrf.Verify(badCtx); err == nil {
		t.Fatal("invalid csrf token must be rejected")
	}
	_ = fmt.Sprint(badCtx.Request.Method())
}
