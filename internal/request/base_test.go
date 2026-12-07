// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 请求对象字段与参数解析单元测试
// +----------------------------------------------------------------------
package request

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestPathFields(t *testing.T) {
	r := httptest.NewRequest("GET", "/en/todo/get?id=12", nil)
	r.Host = "api.example.org:8080"
	w := httptest.NewRecorder()

	req := NewApi(w, r)
	if req.EntryName() != "en" || req.ControllerName() != "todo" || req.ActionName() != "get" {
		t.Errorf("三段解析 = (%q,%q,%q), want (en,todo,get)",
			req.EntryName(), req.ControllerName(), req.ActionName())
	}
	if req.Host(false) != "api.example.org" {
		t.Errorf("Host(false) = %q", req.Host(false))
	}
	if req.Host(true) != "api.example.org:8080" {
		t.Errorf("Host(true) = %q", req.Host(true))
	}
}

func TestRequestQueryParams(t *testing.T) {
	r := httptest.NewRequest("GET", "/en/todo/get?id=12", nil)
	w := httptest.NewRecorder()

	req := NewApi(w, r)
	req.InitRawQuery()

	if got := req.RawParames()["query"]["id"]; len(got) == 0 || got[0] != "12" {
		t.Errorf("RawParames[query][id] = %v", got)
	}
	if got := req.LawParams()["id"]; got == nil {
		t.Error("LawParams 未合并 query 参数")
	}
}

func TestRequestJSONBody(t *testing.T) {
	body := `{"name":"joe","age":18,"tags":["a","b"]}`
	r := httptest.NewRequest("POST", "/en/todo/create", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	w := httptest.NewRecorder()

	req := NewApi(w, r)
	req.InitRawQuery()

	law := req.LawParams()
	if law["name"] == nil || law["name"].([]string)[0] != "joe" {
		t.Errorf("LawParams[name] = %v", law["name"])
	}
	if law["age"] == nil || law["age"].([]string)[0] != "18" {
		t.Errorf("LawParams[age] = %v", law["age"])
	}
}

func TestRequestMimeType(t *testing.T) {
	r := httptest.NewRequest("GET", "/en/todo/get", nil)
	r.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	req := NewApi(w, r)
	if got := req.MimeType(); got != "json" {
		t.Errorf("MimeType() = %q, want json", got)
	}

	r2 := httptest.NewRequest("GET", "/en/todo/list.json", nil)
	req2 := NewApi(httptest.NewRecorder(), r2)
	if got := req2.MimeType(); got != "json" {
		t.Errorf("MimeType() with suffix = %q, want json", got)
	}
}

func TestBodyMaxFromRequestContext(t *testing.T) {
	old := MaxBodySize
	SetMaxBodySize(1 << 20)
	defer SetMaxBodySize(old)

	r := httptest.NewRequest("POST", "/en/todo/create", strings.NewReader(`{"name":"long value"}`))
	r.Header.Set("Content-Type", "application/json")
	r = WithMaxBodySize(r, 4)
	w := httptest.NewRecorder()
	req := NewApi(w, r)
	req.InitRawQuery()
	if !req.BodyTooLarge() {
		t.Fatal("expected request context body limit")
	}
}

func TestRequestBodyTooLarge(t *testing.T) {
	old := MaxBodySize
	SetMaxBodySize(16)
	defer SetMaxBodySize(old)

	body := `{"name":"` + strings.Repeat("x", 100) + `"}`
	r := httptest.NewRequest("POST", "/en/todo/create", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	req := NewApi(w, r)
	req.InitRawQuery()

	if !req.BodyTooLarge() {
		t.Error("BodyTooLarge() = false, want true")
	}
	if len(req.LawParams()) != 0 {
		t.Errorf("LawParams = %v, want empty", req.LawParams())
	}
}
