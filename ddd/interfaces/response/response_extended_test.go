// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Response envelope, localization and writer tests
// +----------------------------------------------------------------------
package response_test

import (
	"embed"
	"errors"
	"net/http"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/interfaces/response"
	"github.com/darkerjoe/liongo/internal/entry/api"
)

type recordingResponse struct {
	headers map[string]string
	code    int
	data    any
	sent    bool
	err     error
}

func (r *recordingResponse) Header(key string) string { return r.headers[key] }
func (r *recordingResponse) SetHeaders(key, val string) api.Response {
	if r.headers == nil {
		r.headers = map[string]string{}
	}
	r.headers[key] = val
	return r
}
func (r *recordingResponse) Data() any                     { return r.data }
func (r *recordingResponse) SetData(data any) api.Response { r.data = data; return r }
func (r *recordingResponse) Code() int                     { return r.code }
func (r *recordingResponse) SetCode(code int) api.Response { r.code = code; return r }
func (r *recordingResponse) Page() int                     { return 0 }
func (r *recordingResponse) SetPage(int) api.Response      { return r }
func (r *recordingResponse) Send() error {
	r.sent = true
	return r.err
}

type fakeLang struct{}

func (fakeLang) Translate(key string, args ...any) string            { return "translated:" + key }
func (fakeLang) TranslateFor(locale, key string, args ...any) string { return "translated:" + key }
func (fakeLang) UseLang(string) error                                { return nil }
func (fakeLang) AddTranslateFile(embed.FS) core.Lang                 { return fakeLang{} }
func (fakeLang) AddSupportedLang(string) core.Lang                   { return fakeLang{} }

func TestSuccessAndWithPage(t *testing.T) {
	env := response.Success(map[string]string{"id": "1"})
	if env.Code != 0 || env.Message != "ok" {
		t.Fatalf("env=%+v", env)
	}
	data, ok := env.Data.(map[string]string)
	if !ok || data["id"] != "1" {
		t.Fatalf("data=%#v", env.Data)
	}

	paged := response.WithPage([]int{1, 2}, 5, 2, 2)
	if paged.Meta == nil || paged.Meta.Pages != 3 || paged.Meta.Total != 5 || paged.Meta.Page != 2 || paged.Meta.Size != 2 {
		t.Fatalf("meta=%+v", paged.Meta)
	}
}

func TestFailForLocalizationAndStatusDefault(t *testing.T) {
	env, status := response.FailFor(nil, "", core.ErrBadRequest("invalid input", nil))
	if status != http.StatusBadRequest || env.Code != 40000 || env.Message != "invalid input" {
		t.Fatalf("bad request status=%d env=%+v", status, env)
	}

	env, status = response.FailFor(fakeLang{}, "zh-CN", &core.AppError{Code: 123, Key: core.ErrKeyInternal})
	if status != http.StatusInternalServerError || env.Code != 123 {
		t.Fatalf("internal status=%d env=%+v", status, env)
	}
	if env.Message != "translated:"+core.ErrKeyInternal {
		t.Fatalf("translated message=%q", env.Message)
	}

	env, status = response.FailFor(nil, "", &core.AppError{Code: 7, HTTPStatus: 0, Message: "custom"})
	if status != http.StatusInternalServerError || env.Message != "internal server error" {
		t.Fatalf("zero status status=%d env=%+v", status, env)
	}

	env, status = response.FailFor(nil, "", errors.New("private detail"))
	if status != http.StatusInternalServerError || env.Code != 50000 || env.Message != "internal server error" {
		t.Fatalf("non app error status=%d env=%+v", status, env)
	}
}

func TestWrite(t *testing.T) {
	if err := response.Write(nil, core.Envelope{}, http.StatusOK); err != nil {
		t.Fatalf("nil response error=%v", err)
	}
	recorder := &recordingResponse{}
	env := core.Envelope{Code: 0, Message: "ok", Data: "payload"}
	if err := response.Write(recorder, env, http.StatusCreated); err != nil {
		t.Fatal(err)
	}
	if !recorder.sent || recorder.code != http.StatusCreated || recorder.data != env {
		t.Fatalf("recorder=%+v", recorder)
	}
	if recorder.headers["Content-Type"] != "application/json; charset=utf-8" {
		t.Fatalf("headers=%v", recorder.headers)
	}
	sendErr := errors.New("send failed")
	recorder.err = sendErr
	if err := response.Write(recorder, env, http.StatusBadRequest); !errors.Is(err, sendErr) {
		t.Fatalf("send error=%v", err)
	}
}
