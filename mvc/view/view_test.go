// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 模板函数与 HTML/JSON 视图测试
// +----------------------------------------------------------------------

package view_test

import (
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"html/template"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/request"
	"github.com/darkerjoe/liongo/v8/internal/response"
	"github.com/darkerjoe/liongo/v8/mvc/view"
)

func renderHTML(t *testing.T, h *view.HTML, accept string, data any) (int, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	hr := httptest.NewRequest("GET", "/en/order/list", nil)
	if accept != "" {
		hr.Header.Set("Accept", accept)
	}
	req := request.NewApi(recorder, hr)
	res := response.NewText(req, nil)
	if err := h.Render(req, res, "order/list", data); err != nil {
		t.Fatal(err)
	}
	return recorder.Code, recorder.Body.String()
}

func TestTemplateFuncs(t *testing.T) {
	if got := view.BuiltinFuncMap()["substr"].(func(any, int, int) string)("abcdef", 1, 3); got != "bcd" {
		t.Errorf("substr = %q", got)
	}
	if got := view.BuiltinFuncMap()["default"].(func(any, any) any)("", "fallback"); got != "fallback" {
		t.Errorf("default = %v", got)
	}
	if got := view.BuiltinFuncMap()["add"].(func(any, any) int64)("2", 3); got != 5 {
		t.Errorf("add = %v", got)
	}
}

func TestHTMLViewWithBuiltinAndCustomFuncs(t *testing.T) {
	fsys := fstest.MapFS{
		"views/layout.html": &fstest.MapFile{Data: []byte(`<html><body>{{template "content" .}}</body></html>`)},
		"views/order/list.html": &fstest.MapFile{Data: []byte(
			`{{define "content"}}{{upper .Name}}|{{substr .Name 0 2}}|{{default .Empty "none"}}|{{.HTML | raw}}|{{hello .Name}}{{end}}`,
		)},
	}
	h, err := view.NewHTML(view.HTMLOptions{
		FS:     fsys,
		Root:   "views",
		Layout: "layout.html",
		FuncMap: template.FuncMap{
			"hello": func(name string) string { return "hi " + name },
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	code, body := renderHTML(t, h, "", map[string]any{
		"Name":  "joe",
		"Empty": "",
		"HTML":  "<b>ok</b>",
	})
	if code != 200 {
		t.Fatalf("status = %d", code)
	}
	for _, want := range []string{"JOE", "jo", "none", "<b>ok</b>", "hi joe"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q: %s", want, body)
		}
	}
}

func TestJSONViewEnvelope(t *testing.T) {
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", "/en/order/list", nil))
	res := response.NewText(req, nil)

	j := view.NewJSON()
	if err := j.Render(req, res, "order/list", map[string]any{"id": 1}); err != nil {
		t.Fatal(err)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"code":0`) || !strings.Contains(body, `"id":1`) {
		t.Fatalf("body = %s", body)
	}
}

func TestJSONPageEnvelope(t *testing.T) {
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", "/en/order/list", nil))
	req.HR().Header.Set("X-Request-Id", "trace-page")
	res := response.NewText(req, nil)

	err := view.NewJSON().Render(req, res, "order/list", core.NewPageData([]int{1, 2}, 5, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	body := recorder.Body.String()
	for _, want := range []string{`"meta"`, `"total":5`, `"trace_id":"trace-page"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q: %s", want, body)
		}
	}
}

type plainView struct{}

func (plainView) Render(api.Request, api.Response, string, any) error { return nil }

func TestNegotiatorErrorFallbackJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", "/en/order/detail.json", nil))
	req.HR().Header.Set("X-Request-Id", "trace-err")
	res := response.NewText(req, nil)

	n := view.NewNegotiator(plainView{}, nil)
	if err := n.RenderError(req, res, 404, "not found"); err != nil {
		t.Fatal(err)
	}
	body := recorder.Body.String()
	for _, want := range []string{`"code":40400`, `"message":"not found"`, `"trace_id":"trace-err"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q: %s", want, body)
		}
	}
}

func TestNegotiatorChoosesByAccept(t *testing.T) {
	recorder := httptest.NewRecorder()
	hr := httptest.NewRequest("GET", "/en/order/list", nil)
	hr.Header.Set("Accept", "text/html")
	req := request.NewApi(recorder, hr)
	res := response.NewText(req, nil)

	n := view.NewNegotiator(view.NewJSON(), nil)
	if err := n.Render(req, res, "order/list", map[string]any{"id": 1}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(recorder.Body.String(), `"code":0`) {
		t.Fatalf("nil HTML 时应回落 JSON: %s", recorder.Body.String())
	}
}

func TestJSONErrorEnvelope(t *testing.T) {
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", "/en/order/detail", nil))
	res := response.NewText(req, nil)

	if err := view.NewJSON().RenderError(req, res, 404, "订单不存在"); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != 404 || !strings.Contains(recorder.Body.String(), "订单不存在") {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}
