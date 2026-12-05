package core

import (
	"embed"
	"testing"
)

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

func TestHTTPErrorMessage(t *testing.T) {
	if got := HTTPErrorMessage(fakeLang{}, "zh-CN", 404); got != "not found localized" {
		t.Fatalf("HTTPErrorMessage() = %q", got)
	}
}
