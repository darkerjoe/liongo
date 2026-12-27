// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Request accessor, form, multipart and body helper tests
// +----------------------------------------------------------------------
package request

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRequestAccessors(t *testing.T) {
	body := strings.NewReader("body")
	request := httptest.NewRequest(http.MethodPost, "/app/todo/read.json?ml=zh-CN&q=1", body)
	request.Host = "sub.example.com:8080"
	request.URL.Host = "sub.example.com:8080"
	request.URL.User = url.UserPassword("user", "pass")
	request.URL.Scheme = "https"
	request.URL.Fragment = "frag"
	request.RemoteAddr = "203.0.113.5:1234"
	request.Header.Set("X-Requested-With", "XMLHttpRequest")
	request.Header.Set("X-PJAX", "true")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Cookie", "sid=abc")
	recorder := httptest.NewRecorder()
	req := NewApi(recorder, request)

	if req.HR() != request || req.RW() != recorder || req.Ctx() != request.Context() {
		t.Fatal("request, response or context accessor mismatch")
	}
	if req.LawUrl() != request.URL || req.LawUrlStr() != request.URL.String() {
		t.Fatalf("url accessors mismatch: %v %q", req.LawUrl(), req.LawUrlStr())
	}
	if req.Method() != http.MethodPost || req.Protocol() != request.Proto || req.ContentLength() != 4 {
		t.Fatalf("method=%q protocol=%q length=%d", req.Method(), req.Protocol(), req.ContentLength())
	}
	if len(req.Header()) == 0 || len(req.Cookie()) != 1 || req.Cookie()[0].Name != "sid" {
		t.Fatalf("header=%v cookie=%v", req.Header(), req.Cookie())
	}
	if req.MimeType() != "json" || req.Lang() != "zh-CN" || req.UrlSuffix() != "json" {
		t.Fatalf("mime=%q lang=%q suffix=%q", req.MimeType(), req.Lang(), req.UrlSuffix())
	}
	if req.Host(false) != "sub.example.com" || req.Host(true) != "sub.example.com:8080" {
		t.Fatalf("host=%q/%q", req.Host(false), req.Host(true))
	}
	if req.ClientIp() == "" || req.Scheme() != "https" || req.Username() != "user" || req.Password() != "pass" || req.Port() != "8080" {
		t.Fatalf("client=%q scheme=%q user=%q pass=%q port=%q", req.ClientIp(), req.Scheme(), req.Username(), req.Password(), req.Port())
	}
	if req.Path() != "/app/todo/read.json" || req.Fragment() != "frag" || req.EntryName() != "app" || req.ControllerName() != "todo" || req.ActionName() != "read.json" {
		t.Fatalf("path=%q entry=%q controller=%q action=%q", req.Path(), req.EntryName(), req.ControllerName(), req.ActionName())
	}
	if req.RootDomain() == "" {
		t.Fatal("root domain should not be empty")
	}
	if req.IsAjax() != true || req.IsPjax() != true || req.IsJson() != true || req.RequestTime().IsZero() {
		t.Fatal("request flag helpers mismatch")
	}
	if req.RawParames() == nil || req.LawParams() == nil {
		t.Fatal("param maps should be initialized")
	}
	req.SetParams(map[string]string{"id": "42"})
	if value, ok := req.Param("id"); !ok || value != "42" {
		t.Fatalf("Param=(%q,%v)", value, ok)
	}
	if req.Params()["id"] != "42" || req.LawParams()["id"] != "42" {
		t.Fatalf("params=%v law=%v", req.Params(), req.LawParams())
	}
}

func TestRequestFormJSONAndMultipartParsing(t *testing.T) {
	formRequest := httptest.NewRequest(http.MethodPost, "/app/todo/create", strings.NewReader("a=1&b=2"))
	formRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form := NewApi(httptest.NewRecorder(), formRequest)
	form.InitRawQuery()
	if got := form.RawParames()["form"]["a"]; len(got) != 1 || got[0] != "1" {
		t.Fatalf("form raw=%v", form.RawParames())
	}
	if form.LawParams()["b"] == nil {
		t.Fatal("form params were not merged")
	}

	jsonRequest := httptest.NewRequest(http.MethodPost, "/app/todo/create", strings.NewReader(`{"s":"x","n":1,"nil":null,"b":true,"o":{"k":"v"}}`))
	jsonRequest.Header.Set("Content-Type", "application/json; charset=utf-8")
	jsonReq := NewApi(httptest.NewRecorder(), jsonRequest)
	jsonReq.InitRawQuery()
	body := jsonReq.RawParames()["body"]
	if body["s"][0] != "x" || body["n"][0] != "1" || body["nil"][0] != "" || body["b"][0] != "true" || body["o"][0] != `{"k":"v"}` {
		t.Fatalf("json body=%v", body)
	}

	multiRequest := httptest.NewRequest(http.MethodPost, "/app/todo/create", strings.NewReader(`{"a":1} {"b":2}`))
	multiRequest.Header.Set("Content-Type", "application/json")
	multi := NewApi(httptest.NewRecorder(), multiRequest)
	multi.InitRawQuery()
	if len(multi.LawParams()) != 0 {
		t.Fatalf("multiple JSON values should not merge params: %v", multi.LawParams())
	}

	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	if err := writer.WriteField("field", "value"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("file", "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	multipartRequest := httptest.NewRequest(http.MethodPost, "/app/todo/create", &buffer)
	multipartRequest.Header.Set("Content-Type", writer.FormDataContentType())
	multipartReq := NewApi(httptest.NewRecorder(), multipartRequest)
	multipartReq.InitRawQuery()
	if multipartReq.LawParams()["field"] == nil {
		t.Fatalf("multipart params=%v", multipartReq.LawParams())
	}
}

func TestRequestBodyHelpers(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("abc"))
	req := NewApi(httptest.NewRecorder(), request)
	data, err := req.MulBody()
	if err != nil || string(data) != "abc" {
		t.Fatalf("MulBody=(%q,%v)", data, err)
	}
	noGetBody := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("xyz"))
	noGetBody.GetBody = nil
	noGetBodyReq := NewApi(httptest.NewRecorder(), noGetBody)
	data, err = noGetBodyReq.MulBody()
	if err != nil || string(data) != "xyz" {
		t.Fatalf("MulBody without GetBody=(%q,%v)", data, err)
	}
}
