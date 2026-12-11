// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 虚拟 Cookie 参数解析测试
// +----------------------------------------------------------------------

package request

import (
	"testing"
)

func TestCookieValueParsing(t *testing.T) {
	items := map[string]any{
		"value":    "abc",
		"path":     "/",
		"domain":   "a.example",
		"maxAge":   "60",
		"secure":   "true",
		"httpOnly": "true",
		"sameSite": "2",
	}

	if got := cookieString(items, "value", ""); got != "abc" {
		t.Errorf("value = %q", got)
	}
	if got := cookieInt(items, "maxAge", 0); got != 60 {
		t.Errorf("maxAge = %d", got)
	}
	if got := cookieBool(items, "secure", false); !got {
		t.Error("secure 应为 true")
	}
	if got := cookieInt(items, "sameSite", 0); got != 2 {
		t.Errorf("sameSite = %d", got)
	}
	// 非法值回退默认值, 不 panic
	if got := cookieInt(items, "sameSite", 1); got != 2 {
		t.Errorf("sameSite = %d", got)
	}
	if got := cookieInt(map[string]any{"maxAge": "bad"}, "maxAge", 7); got != 7 {
		t.Errorf("非法 maxAge 应回退默认值, got %d", got)
	}
	if got := cookieBool(map[string]any{"secure": "not-bool"}, "secure", true); !got {
		t.Error("非法 secure 应回退默认值")
	}
}
