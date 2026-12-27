// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: netx edge coverage
// +----------------------------------------------------------------------
package netx

import (
	"bytes"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestParseURLPatternEdges(t *testing.T) {
	entry, controller, action, params, err := ParseUrlPattern("/<entry>/<controller>/<action>", "/app/user/show/42/hello")
	if err != nil {
		t.Fatalf("ParseUrlPattern: %v", err)
	}
	if entry != "app" || controller != "user" || action != "show" {
		t.Fatalf("got %q %q %q", entry, controller, action)
	}
	if params.Get("42") != "hello" {
		t.Fatalf("params = %v", params)
	}
	if _, _, _, _, err := ParseUrlPattern("/<entry>/<controller>/<action>", "/only/one"); err == nil {
		t.Fatal("short path should fail")
	}
	if _, _, _, _, err := ParseUrlPattern("/<entry>/<controller>/<action>", "/app/user/show"); err != nil {
		t.Fatalf("three segments: %v", err)
	}
	if _, _, _, _, err := ParseUrlPattern("/<entry>/<controller>/<action>/fixed", "/app/user/show/other"); err == nil {
		t.Fatal("static segment mismatch should fail")
	}
	if _, _, _, _, err := ParseUrlPattern("/<entry>/<controller>", "/a/b"); err == nil {
		t.Fatal("missing placeholder should fail")
	}
}

func TestClientIPAndHeaders(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "192.0.2.10:1234"
	if got := FuncParseClientIp(request); got != "192.0.2.10" {
		t.Fatalf("remote IP = %q", got)
	}
	request.Header.Set("X-Real-IP", "198.51.100.7")
	if got := FuncParseClientIp(request); got != "198.51.100.7" {
		t.Fatalf("real IP = %q", got)
	}
	request.Header.Del("X-Real-IP")
	request.Header.Set("X-Forwarded-For", "invalid,203.0.113.9")
	if got := FuncParseClientIp(request); got != "203.0.113.9" {
		t.Fatalf("forwarded IP = %q", got)
	}

	original := maps.Clone(def)
	defer func() { maps.Copy(def, original) }()
	header := NewTypeHttpHeader().WithHost("example.com").WithAccept("text/plain").WithAcceptEncoding("identity").
		WithAcceptLanguage("en").WithCacheControl(60).WithConnection("close").WithUserAgent("test-agent").
		WithCustomize("X-Test", "1")
	if header.Get()["Host"] != "example.com" || header.Get()["Accept"] != "text/plain" {
		t.Fatalf("headers = %v", header.Get())
	}
	if err := header.Set(nil); err == nil {
		t.Fatal("Set(nil) should fail")
	}
	request = httptest.NewRequest(http.MethodGet, "/", nil)
	if err := header.Set(request); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if request.Header.Get("X-Test") != "1" {
		t.Fatalf("request headers = %v", request.Header)
	}
}

func TestStdoutResponseWriterAndLanguage(t *testing.T) {
	writer := NewStdoutResponseWriter()
	if writer.Header() == nil {
		t.Fatal("nil header")
	}
	writer.Header().Set("X-Test", "1")
	writer.WriteHeader(http.StatusCreated)
	if writer.status != http.StatusCreated {
		t.Fatalf("status = %d", writer.status)
	}
	if _, err := writer.Write([]byte("ok")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got := SanitizeLanguage("zh-CN<script>"); got != "zh-CNscript" {
		t.Fatalf("sanitize = %q", got)
	}
	if got := SanitizeLanguage("abcdefghijklmnopqrstuvwxyz"); len(got) != 20 {
		t.Fatalf("long language = %q", got)
	}
	if got := ParseAcceptLanguage("zh-CN,zh;q=0.9"); got != "zh-CN" {
		t.Fatalf("accept language = %q", got)
	}
	if got := ParseAcceptLanguage(""); got != "" {
		t.Fatalf("empty accept language = %q", got)
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := ExtractLang(request, "lang", "lang"); got != "" {
		t.Fatalf("empty language = %q", got)
	}
	request.Header.Set("Accept-Language", "zh-CN;q=0.9,en;q=0.8")
	if got := ExtractLang(request, "lang", "lang"); got != "zh-CN" {
		t.Fatalf("header language = %q", got)
	}
}

func TestDomainAndResponseWriterEdges(t *testing.T) {
	if got := FuncParseDomain(""); got.RootDomain != "" {
		t.Fatalf("empty domain = %+v", got)
	}
	if got := FuncParseDomain("https://example.com:8080/path"); got.RootDomain != "example.com" {
		t.Fatalf("domain with port = %+v", got)
	}
	if got := FuncCleanDomain("http://[::1]:8080/path"); got != "[::1]:8080" {
		t.Fatalf("ipv6 clean = %q", got)
	}
	_ = FuncFindRootDomain([]string{"www", "example", "com"})
	writer := &TypeStdoutResponseWriter{header: make(http.Header), status: 0}
	if _, err := writer.Write([]byte("x")); err != nil {
		t.Fatalf("Write fallback: %v", err)
	}
	if writer.status != http.StatusOK {
		t.Fatalf("fallback status = %d", writer.status)
	}
	values := url.Values{}
	values.Add("a", "b")
	if values.Get("a") != "b" {
		t.Fatal("url values mismatch")
	}
	var _ = bytes.MinRead
}
