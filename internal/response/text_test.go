// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: text 响应驱动单元测试
// +----------------------------------------------------------------------
package response

import (
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/internal/request"
)

func TestTextSend(t *testing.T) {
	r := httptest.NewRequest("GET", "/app/order/list", nil)
	w := httptest.NewRecorder()
	req := request.NewApi(w, r)

	res := NewText(req, nil)
	res.SetCode(201).SetHeaders("X-Custom", "yes").SetData("hello")

	if err := res.Send(); err != nil {
		t.Fatalf("Send() error: %v", err)
	}
	if w.Code != 201 {
		t.Errorf("status = %d, want 201", w.Code)
	}
	if got := w.Body.String(); got != "hello" {
		t.Errorf("body = %q, want %q", got, "hello")
	}
	if got := w.Header().Get("X-Custom"); got != "yes" {
		t.Errorf("X-Custom = %q, want yes", got)
	}
	if got := w.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if err := res.Send(); err == nil {
		t.Error("二次 Send() 应返回错误")
	}
}
