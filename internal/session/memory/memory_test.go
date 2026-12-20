// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Memory Session 测试
// +----------------------------------------------------------------------

package memory

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/request"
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

func TestSessionIsolation(t *testing.T) {
	cfg := map[string]any{"secret": "test-secret", "cookie_name": "sid"}

	sess1, w := newSession(t, cfg, "")
	sess1.Set("a", "1")
	_ = sess1.Save()
	cookie := w.Result().Cookies()[0].Value

	sess2, _ := newSession(t, cfg, cookie)
	// 第二个会话加载后, 第一个会话再写不应影响它
	sess1.Set("b", "2")
	if _, ok := sess2.Get("b"); ok {
		t.Fatal("同一会话的两个请求不应共享 values map")
	}
}

func TestStoreCloneAndGC(t *testing.T) {
	store := NewStore()
	values := map[string]any{"a": 1}
	store.save("id-1", values, time.Now().Add(time.Hour))
	values["a"] = 2 // 修改原 map 不应影响存储

	data, ok := store.load("id-1")
	if !ok || data.values["a"] != 1 {
		t.Fatalf("存储应保存快照, got %v", data.values)
	}

	store.save("id-2", map[string]any{}, time.Now().Add(-time.Hour))
	if removed := store.GC(); removed != 1 {
		t.Fatalf("GC 清理 %d 条, want 1", removed)
	}
	if store.Count() != 1 {
		t.Fatalf("GC 后 count=%d, want 1", store.Count())
	}
}

func TestSessionConcurrentSameID(t *testing.T) {
	cfg := map[string]any{"secret": "test-secret", "cookie_name": "sid"}

	seed, w := newSession(t, cfg, "")
	seed.Set("base", "1")
	_ = seed.Save()
	cookie := w.Result().Cookies()[0].Value

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sess, _ := newSession(t, cfg, cookie)
			for j := 0; j < 20; j++ {
				sess.Set("k", idx)
				_ = sess.Save()
			}
		}(i)
	}
	wg.Wait()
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
