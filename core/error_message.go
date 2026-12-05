// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 错误消息的边界翻译
// +----------------------------------------------------------------------
package core

import (
	"fmt"
	"net/http"
)

// HTTPStatusKey 返回 HTTP 状态码对应的消息键。
func HTTPStatusKey(status int) string {
	return fmt.Sprintf("error.http.%d", status)
}

// TranslateKey 按 locale 翻译 key；翻译缺失时返回 fallback。
func TranslateKey(lang Lang, locale, key, fallback string, args ...any) string {
	if locale == "" {
		locale = "en"
	}
	if lang != nil {
		if translator, ok := lang.(LocaleTranslator); ok {
			if text := translator.TranslateFor(locale, key, args...); text != "" && text != key {
				return text
			}
		}
	}
	return fallback
}

// ErrorMessage 返回错误对应的用户展示文案。
// AppError 优先使用 Key 翻译，其次使用 Message，最后回退通用 500 文案。
func ErrorMessage(lang Lang, locale string, err error) string {
	if appErr, ok := AsAppError(err); ok {
		// 自定义 Message 优先；等于该 key 的默认文案时视为“未自定义”，走翻译。
		if appErr.Message != "" && (appErr.Key == "" || appErr.Message != ErrorDefaultMessage(appErr.Key)) {
			return appErr.Message
		}
		if appErr.Key != "" {
			fallback := ErrorDefaultMessage(appErr.Key)
			if fallback == "" {
				fallback = "internal server error"
			}
			return TranslateKey(lang, locale, appErr.Key, fallback, appErr.Args...)
		}
		if appErr.Message != "" {
			return appErr.Message
		}
	}
	return TranslateKey(lang, locale, ErrKeyInternal, "internal server error")
}

// HTTPErrorMessage 返回 HTTP 状态码对应的通用文案。
func HTTPErrorMessage(lang Lang, locale string, status int) string {
	return TranslateKey(lang, locale, HTTPStatusKey(status), http.StatusText(status))
}
