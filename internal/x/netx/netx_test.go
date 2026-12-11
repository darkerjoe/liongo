// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：netx_test.go
// +----------------------------------------------------------------------

package netx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseDomain(t *testing.T) {
	info := FuncParseDomain("https://www.example.com/path")
	if info.RootDomain != "example.com" || info.Prefix != "www" || info.FirstLabel != "www" {
		t.Fatalf("info=%+v", info)
	}
	if got := FuncParseDomain("localhost"); got.RootDomain != "localhost" {
		t.Fatalf("localhost=%+v", got)
	}
}

func TestExtractLang(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/?lang=zh-CN", nil)
	if got := ExtractLang(request, "lang", "lang"); got != "zh-CN" {
		t.Fatalf("query lang=%q", got)
	}
	request = httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: "lang", Value: "en"})
	if got := ExtractLang(request, "lang", "lang"); got != "en" {
		t.Fatalf("cookie lang=%q", got)
	}
	request = httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	if got := ExtractLang(request, "lang", "lang"); got != "zh-CN" {
		t.Fatalf("header lang=%q", got)
	}
}

func TestSanitizeLanguage(t *testing.T) {
	if got := SanitizeLanguage("zh-CN<script>"); got != "zh-CNscript" {
		t.Fatalf("sanitize=%q", got)
	}
}
