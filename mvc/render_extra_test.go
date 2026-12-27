// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC dispatcher render result and view error tests
// +----------------------------------------------------------------------
package mvc_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/internal/entry/api"
	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
)

type renderController struct{}

func (renderController) Empty(*mvc.Context) (any, error) { return nil, nil }
func (renderController) NoContent(*mvc.Context) (any, error) {
	return mvc.NoContent{}, nil
}
func (renderController) Redirect(*mvc.Context) (any, error) {
	return mvc.Redirect{URL: "/next"}, nil
}
func (renderController) RedirectPtr(*mvc.Context) (any, error) {
	return &mvc.Redirect{URL: "/next2", Code: http.StatusMovedPermanently}, nil
}
func (renderController) ViewData(*mvc.Context) (any, error) {
	return mvc.ViewData{Data: map[string]any{"view": "data"}}, nil
}
func (renderController) ViewDataPtr(*mvc.Context) (any, error) {
	return &mvc.ViewData{Template: "ignored", Data: map[string]any{"view": "ptr"}}, nil
}
func (renderController) Plain(*mvc.Context) (any, error) {
	return map[string]any{"plain": true}, nil
}
func (renderController) ContextRender(ctx *mvc.Context) (any, error) {
	if err := ctx.Render("", map[string]any{"render": true}); err != nil {
		return nil, err
	}
	return nil, mvc.ErrHandled
}

type failingView struct{}

func (failingView) Render(api.Request, api.Response, string, any) error {
	return errors.New("render failed")
}

func renderDispatcher(v view.View) *mvc.Dispatcher {
	d := mvc.New(mvc.Options{View: v})
	d.Controller("render", &renderController{})
	return d
}

func TestDispatcherRenderResultTypes(t *testing.T) {
	d := renderDispatcher(view.NewJSON())
	cases := []struct {
		path     string
		status   int
		body     string
		location string
	}{
		{path: "/en/render/empty", status: http.StatusNoContent},
		{path: "/en/render/nocontent", status: http.StatusNoContent},
		{path: "/en/render/redirect", status: http.StatusFound, location: "/next"},
		{path: "/en/render/redirectptr", status: http.StatusMovedPermanently, location: "/next2"},
		{path: "/en/render/viewdata", status: http.StatusOK, body: `"view":"data"`},
		{path: "/en/render/viewdataptr", status: http.StatusOK, body: `"view":"ptr"`},
		{path: "/en/render/plain", status: http.StatusOK, body: `"plain":true`},
		{path: "/en/render/contextrender", status: http.StatusOK, body: `"render":true`},
	}
	for _, tc := range cases {
		recorder := httptest.NewRecorder()
		d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if recorder.Code != tc.status {
			t.Fatalf("path=%s status=%d body=%s", tc.path, recorder.Code, recorder.Body.String())
		}
		if tc.location != "" && recorder.Header().Get("Location") != tc.location {
			t.Fatalf("path=%s location=%q", tc.path, recorder.Header().Get("Location"))
		}
		if tc.body != "" && !strings.Contains(recorder.Body.String(), tc.body) {
			t.Fatalf("path=%s body=%s", tc.path, recorder.Body.String())
		}
	}
}

func TestDispatcherRenderViewFailure(t *testing.T) {
	d := renderDispatcher(failingView{})
	for _, path := range []string{"/en/render/plain", "/en/render/viewdata", "/en/render/viewdataptr"} {
		recorder := httptest.NewRecorder()
		d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("path=%s status=%d body=%s", path, recorder.Code, recorder.Body.String())
		}
	}
}
