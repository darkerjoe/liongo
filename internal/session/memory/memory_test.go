// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Memory Session 测试
// +----------------------------------------------------------------------
package memory

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/request"
)

func newSession(t *testing.T, cfg map[string]any, cookieValue string) (core.Session, *httptest.ResponseRecorder) {
	t.Helper()
	w := httptest.NewRecorder()
	hr := httptest.NewRequest("GET", "/en/app/demo/index", nil)
	if cookieValue != "" {
		hr.AddCookie(&http.Cookie{Name: "sid", Value: cookieValue})
	}
	req := request.NewApi(w, hr)
	sess, err := New(req, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return sess, w
}

func TestSessionRoundTrip(t *testing.T) {
	cfg := map[string]any{"secret": "test-secret", "cookie_name": "sid"}

	sess, w := newSession(t, cfg, "")
	sess.Set("uid", "42")
	if err := sess.Save(); err != nil {
		t.Fatal(err)
	}

	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("Save 未下发 Cookie")
	}

	sess2, _ := newSession(t, cfg, cookies[0].Value)
	if value, ok := sess2.Get("uid"); !ok || value != "42" {
		t.Fatalf("恢复会话失败: %v %v", value, ok)
	}
}

func TestSessionTamperedCookie(t *testing.T) {
	cfg := map[string]any{"secret": "test-secret", "cookie_name": "sid"}

	sess, w := newSession(t, cfg, "")
	sess.Set("uid", "42")
	_ = sess.Save()
	value := w.Result().Cookies()[0].Value

	sess2, _ := newSession(t, cfg, value+"x")
	if _, ok := sess2.Get("uid"); ok {
		t.Fatal("被篡改的 Cookie 不应恢复会话")
	}
}

func TestSessionRegenerate(t *testing.T) {
	cfg := map[string]any{"secret": "test-secret", "cookie_name": "sid"}

	sess, w := newSession(t, cfg, "")
	sess.Set("uid", "42")
	_ = sess.Save()
	oldCookie := w.Result().Cookies()[0].Value

	if err := sess.Regenerate(); err != nil {
		t.Fatal(err)
	}

	sess2, _ := newSession(t, cfg, oldCookie)
	if _, ok := sess2.Get("uid"); ok {
		t.Fatal("Regenerate 后旧 ID 应失效")
	}
}
