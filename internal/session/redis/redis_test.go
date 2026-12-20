// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Redis Session 测试
// +----------------------------------------------------------------------

package redis

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/request"
	"github.com/darkerjoe/liongo/v8/internal/x/redisx/redistest"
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

func configFor(t *testing.T, server *redistest.Server) map[string]any {
	t.Helper()
	host, port, err := net.SplitHostPort(server.Addr)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]any{
		"host": host, "port": port,
		"secret": "test-secret", "cookie_name": "sid",
		"prefix": "test:sess:",
	}
}

func TestRedisSessionRoundTrip(t *testing.T) {
	server := redistest.Start(t)
	defer server.Close()
	defer CloseClients()

	cfg := configFor(t, server)
	sess, w := newSession(t, cfg, "")
	sess.Set("uid", "42")
	if err := sess.Save(); err != nil {
		t.Fatalf("Save error: %v", err)
	}
	if _, ok := server.Get("test:sess:" + sess.Id()); !ok {
		t.Fatal("会话未写入 Redis")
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

func TestRedisSessionRegenerate(t *testing.T) {
	server := redistest.Start(t)
	defer server.Close()
	defer CloseClients()

	cfg := configFor(t, server)
	sess, w := newSession(t, cfg, "")
	sess.Set("uid", "42")
	_ = sess.Save()
	oldCookie := w.Result().Cookies()[0].Value

	if err := sess.Regenerate(); err != nil {
		t.Fatalf("Regenerate error: %v", err)
	}

	sess2, _ := newSession(t, cfg, oldCookie)
	if _, ok := sess2.Get("uid"); ok {
		t.Fatal("Regenerate 后旧 ID 应失效")
	}
}

func TestRedisSessionRegenerateSingleCookie(t *testing.T) {
	server := redistest.Start(t)
	defer server.Close()
	defer CloseClients()

	cfg := configFor(t, server)
	sess, w := newSession(t, cfg, "")
	sess.Set("uid", "42")
	_ = sess.Save()

	if err := sess.Regenerate(); err != nil {
		t.Fatal(err)
	}
	if got := len(w.Result().Cookies()); got != 2 {
		// Save 一次 + Regenerate 一次 = 2 个 Set-Cookie, 但同一个 ID 不应重复
		t.Fatalf("Set-Cookie 数量 = %d, want 2", got)
	}
	if w.Result().Cookies()[0].Value == w.Result().Cookies()[1].Value {
		t.Fatal("Regenerate 后 Cookie 应更换")
	}
}

func TestRedisSessionTampered(t *testing.T) {
	server := redistest.Start(t)
	defer server.Close()
	defer CloseClients()

	cfg := configFor(t, server)
	sess, w := newSession(t, cfg, "")
	sess.Set("uid", "42")
	_ = sess.Save()

	sess2, _ := newSession(t, cfg, w.Result().Cookies()[0].Value+"x")
	if _, ok := sess2.Get("uid"); ok {
		t.Fatal("被篡改的 Cookie 不应恢复会话")
	}
}
