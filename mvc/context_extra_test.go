// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC context input, redirect and binding edge tests
// +----------------------------------------------------------------------
package mvc_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/internal/request"
	"github.com/darkerjoe/liongo/internal/response"
	"github.com/darkerjoe/liongo/mvc"
)

func TestContextInputAndRedirect(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/en/order/list?q=query", nil)
	ctx := bindContext(t, req)
	ctx.Request.SetParams(map[string]string{"id": "42"})
	if ctx.Input("id") != "42" || ctx.Input("q") != "query" {
		t.Fatalf("route/query input mismatch: %q %q", ctx.Input("id"), ctx.Input("q"))
	}
	ctx.Request.LawParams()["body"] = []string{"body-value"}
	if ctx.Input("body") != "body-value" || ctx.Input("missing") != "" {
		t.Fatalf("body input mismatch: %q", ctx.Input("body"))
	}

	recorder := httptest.NewRecorder()
	apiReq := request.NewApi(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	redirectCtx := &mvc.Context{Request: apiReq, Response: response.NewText(apiReq, nil)}
	if err := redirectCtx.Redirect("/next", 0); err != nil {
		t.Fatalf("redirect error=%v", err)
	}
	if recorder.Code != http.StatusFound || recorder.Header().Get("Location") != "/next" {
		t.Fatalf("redirect code=%d location=%q", recorder.Code, recorder.Header().Get("Location"))
	}
}

func TestContextBindJSONAndFormEdges(t *testing.T) {
	jsonReq := httptest.NewRequest(http.MethodPost, "/en/bind/submit", strings.NewReader(`{"name":"joe","age":18}`))
	jsonReq.Header.Set("Content-Type", "application/json")
	jsonCtx := bindContext(t, jsonReq)
	var jsonPayload bindPayload
	if err := jsonCtx.BindJSON(&jsonPayload); err != nil || jsonPayload.Name != "joe" || jsonPayload.Age != 18 {
		t.Fatalf("BindJSON payload=%+v err=%v", jsonPayload, err)
	}
	badReq := httptest.NewRequest(http.MethodPost, "/en/bind/submit", strings.NewReader(`{"age":"not-a-number"}`))
	badReq.Header.Set("Content-Type", "application/json")
	var badPayload bindPayload
	if err := bindContext(t, badReq).BindJSON(&badPayload); err == nil {
		t.Fatal("invalid numeric JSON field should fail")
	}
	if err := jsonCtx.BindJSON(nil); err == nil {
		t.Fatal("nil bind target should fail")
	}

	formReq := httptest.NewRequest(http.MethodGet, "/en/bind/submit?name=joe&age=18", nil)
	formCtx := bindContext(t, formReq)
	var formPayload bindPayload
	if err := formCtx.BindForm(&formPayload); err != nil || formPayload.Name != "joe" || formPayload.Age != 18 {
		t.Fatalf("BindForm payload=%+v err=%v", formPayload, err)
	}
}

func TestValidationErrorAndActionSpecString(t *testing.T) {
	if got := (&mvc.ValidationError{Fields: map[string][]string{"name": {"required"}}}).Error(); got == "" {
		t.Fatal("validation error string is empty")
	}
	spec := mvc.ActionSpec{Methods: []string{"GET"}, ContentTypes: []string{"application/json"}, Template: "home/index"}
	if got := spec.String(); !strings.Contains(got, "GET") || !strings.Contains(got, "home/index") {
		t.Fatalf("action string=%q", got)
	}
}
