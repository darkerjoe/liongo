// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 错误模型单元测试
// +----------------------------------------------------------------------
package core

import (
	"embed"
	"errors"
	"testing"
)

func TestAppErrorChain(t *testing.T) {
	base := errors.New("db down")
	err := ErrInternal("查询失败", base)

	if got := HTTPStatusOf(err); got != 500 {
		t.Errorf("HTTPStatusOf = %d, want 500", got)
	}
	if !errors.Is(err, base) {
		t.Error("errors.Is 应能命中底层错误")
	}
	appErr, ok := AsAppError(err)
	if !ok || appErr.Code != 50000 {
		t.Errorf("AsAppError = %+v, %v", appErr, ok)
	}
	if HTTPStatusOf(errors.New("plain")) != 500 {
		t.Error("普通错误应映射 500")
	}
}

func TestAppErrorConstructors(t *testing.T) {
	cases := []struct {
		err    *AppError
		status int
		code   int
	}{
		{ErrBadRequest("bad", nil), 400, 40000},
		{ErrUnauthorized("no", nil), 401, 40100},
		{ErrForbidden("deny", nil), 403, 40300},
		{ErrNotFound("none", nil), 404, 40400},
		{ErrConflict("dup", nil), 409, 40900},
	}
	for _, item := range cases {
		if item.err.HTTPStatus != item.status || item.err.Code != item.code {
			t.Errorf("%+v 期望 status=%d code=%d", item.err, item.status, item.code)
		}
	}
}

type fakeLang struct{}

func (fakeLang) Translate(key string, args ...any) string { return key }
func (fakeLang) UseLang(lang string) error                { return nil }
func (fakeLang) AddTranslateFile(embed.FS) Lang           { return fakeLang{} }
func (fakeLang) AddSupportedLang(lang string) Lang        { return fakeLang{} }

func (fakeLang) TranslateFor(locale, key string, args ...any) string {
	switch key {
	case ErrKeyBadRequest:
		return "bad request localized"
	case HTTPStatusKey(404):
		return "not found localized"
	}
	return key
}

func TestErrorMessageUsesKey(t *testing.T) {
	err := ErrBadRequest("", nil)
	if got := ErrorMessage(fakeLang{}, "zh-CN", err); got != "bad request localized" {
		t.Fatalf("ErrorMessage() = %q", got)
	}
}

func TestErrorMessageFallsBackToMessage(t *testing.T) {
	err := &AppError{Code: 40000, HTTPStatus: 400, Key: "error.missing", Message: "fallback"}
	if got := ErrorMessage(fakeLang{}, "zh-CN", err); got != "fallback" {
		t.Fatalf("ErrorMessage() = %q", got)
	}
}

func TestErrorMessageKeepsCustomMessage(t *testing.T) {
	err := ErrNotFound("订单不存在", nil)
	if got := ErrorMessage(fakeLang{}, "zh-CN", err); got != "订单不存在" {
		t.Fatalf("ErrorMessage() = %q", got)
	}
}

func TestHTTPErrorMessage(t *testing.T) {
	if got := HTTPErrorMessage(fakeLang{}, "zh-CN", 404); got != "not found localized" {
		t.Fatalf("HTTPErrorMessage() = %q", got)
	}
}
