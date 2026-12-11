// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Http Cookie 驱动并发与 Save 测试
// +----------------------------------------------------------------------

package cookie

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestHttpConcurrent(t *testing.T) {
	ck := NewHttp(nil)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ck.Set(&http.Cookie{Name: "session", Value: "v"})
			_ = ck.Has("session")
			_ = ck.Get("session")
			ck.Del("session")
		}()
	}
	wg.Wait()
}

func TestHttpSaveClears(t *testing.T) {
	ck := NewHttp(nil)
	ck.Set(&http.Cookie{Name: "a", Value: "1"})
	ck.Set(&http.Cookie{Name: "b", Value: "2"})

	w := httptest.NewRecorder()
	ck.Save(w)

	if got := len(w.Result().Cookies()); got != 2 {
		t.Errorf("Set-Cookie 数量 = %d, want 2", got)
	}
	if ck.Has("a") || ck.Has("b") {
		t.Error("Save 后应清空内部 map")
	}
	// 再次 Save 不应重复下发
	w2 := httptest.NewRecorder()
	ck.Save(w2)
	if got := len(w2.Result().Cookies()); got != 0 {
		t.Errorf("二次 Save Set-Cookie = %d, want 0", got)
	}
}
