// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 错误模型：类型、错误码、消息翻译
// +----------------------------------------------------------------------
package core

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError 应用错误: 业务码 + HTTP 状态码 + 可展示消息 + 原因链
type AppError struct {
	Code       int    // 业务错误码
	HTTPStatus int    // HTTP 状态码
	Key        string // i18n 消息键, 为空时用 Message
	Args       []any  // 消息参数
	Message    string // 可展示给用户的消息/默认文案
	Cause      error  // 底层原因(不对外暴露)
}

// Error 实现 error 接口
func (e *AppError) Error() string {
	message := e.Message
	if message == "" {
		message = e.Key
	}
	if e.Cause != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, message, e.Cause)
	}
	return fmt.Sprintf("[%d] %s", e.Code, message)
}

// Unwrap 支持 errors.Is/As
func (e *AppError) Unwrap() error { return e.Cause }

// NewAppError 创建应用错误
func NewAppError(code, httpStatus int, message string) *AppError {
	return &AppError{Code: code, HTTPStatus: httpStatus, Message: message}
}

// WrapAppError 包装底层错误
func WrapAppError(cause error, code, httpStatus int, message string) *AppError {
	return &AppError{Code: code, HTTPStatus: httpStatus, Message: message, Cause: cause}
}

// AsAppError 从错误链中提取 AppError
func AsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

// HTTPStatusOf 返回错误对应的 HTTP 状态码, 非 AppError 一律 500
func HTTPStatusOf(err error) int {
	if appErr, ok := AsAppError(err); ok && appErr.HTTPStatus > 0 {
		return appErr.HTTPStatus
	}
	return http.StatusInternalServerError
}

// ---------- 常用错误构造
// ErrBadRequest 参数错误(400)
func ErrBadRequest(message string, cause error) *AppError {
	if message == "" {
		message = "bad request"
	}
	return &AppError{Code: 40000, HTTPStatus: http.StatusBadRequest, Key: ErrKeyBadRequest, Message: message, Cause: cause}
}

// ErrUnauthorized 未登录(401)
func ErrUnauthorized(message string, cause error) *AppError {
	if message == "" {
		message = "unauthorized"
	}
	return &AppError{Code: 40100, HTTPStatus: http.StatusUnauthorized, Key: ErrKeyUnauthorized, Message: message, Cause: cause}
}

// ErrForbidden 无权限(403)
func ErrForbidden(message string, cause error) *AppError {
	if message == "" {
		message = "forbidden"
	}
	return &AppError{Code: 40300, HTTPStatus: http.StatusForbidden, Key: ErrKeyForbidden, Message: message, Cause: cause}
}

// ErrNotFound 资源不存在(404)
func ErrNotFound(message string, cause error) *AppError {
	if message == "" {
		message = "not found"
	}
	return &AppError{Code: 40400, HTTPStatus: http.StatusNotFound, Key: ErrKeyNotFound, Message: message, Cause: cause}
}

// ErrConflict 冲突(409)
func ErrConflict(message string, cause error) *AppError {
	if message == "" {
		message = "conflict"
	}
	return &AppError{Code: 40900, HTTPStatus: http.StatusConflict, Key: ErrKeyConflict, Message: message, Cause: cause}
}

// ErrInternal 内部错误(500)
func ErrInternal(message string, cause error) *AppError {
	if message == "" {
		message = "internal server error"
	}
	return &AppError{Code: 50000, HTTPStatus: http.StatusInternalServerError, Key: ErrKeyInternal, Message: message, Cause: cause}
}

// 框架内置错误消息键。
const (
	ErrKeyBadRequest   = "error.bad_request"
	ErrKeyUnauthorized = "error.unauthorized"
	ErrKeyForbidden    = "error.forbidden"
	ErrKeyNotFound     = "error.not_found"
	ErrKeyConflict     = "error.conflict"
	ErrKeyInternal     = "error.internal"
	ErrKeyRequestNil   = "error.request.nil"
	ErrKeyServiceNF    = "error.service.not_found"
	ErrKeyBindTarget   = "error.bind.target"
	ErrKeyBindField    = "error.bind.field"
)

// ErrorSpec 错误码的静态定义。
type ErrorSpec struct {
	Code           int
	HTTPStatus     int
	Key            string
	DefaultMessage string
}

var (
	// ErrSpecBadRequest 参数错误
	ErrSpecBadRequest = ErrorSpec{40000, 400, ErrKeyBadRequest, "bad request"}
	// ErrSpecUnauthorized 未认证
	ErrSpecUnauthorized = ErrorSpec{40100, 401, ErrKeyUnauthorized, "unauthorized"}
	// ErrSpecForbidden 无权限
	ErrSpecForbidden = ErrorSpec{40300, 403, ErrKeyForbidden, "forbidden"}
	// ErrSpecNotFound 资源不存在
	ErrSpecNotFound = ErrorSpec{40400, 404, ErrKeyNotFound, "not found"}
	// ErrSpecConflict 冲突
	ErrSpecConflict = ErrorSpec{40900, 409, ErrKeyConflict, "conflict"}
	// ErrSpecInternal 内部错误
	ErrSpecInternal = ErrorSpec{50000, 500, ErrKeyInternal, "internal server error"}
	// ErrSpecRequestNil 请求为空
	ErrSpecRequestNil = ErrorSpec{40000, 400, ErrKeyRequestNil, "invalid request"}
	// ErrSpecServiceNotFound 用例服务不存在
	ErrSpecServiceNotFound = ErrorSpec{40400, 404, ErrKeyServiceNF, "service not found"}
	// ErrSpecBindTarget 绑定目标非法
	ErrSpecBindTarget = ErrorSpec{40000, 400, ErrKeyBindTarget, "invalid bind target"}
	// ErrSpecBindField 字段绑定失败
	ErrSpecBindField = ErrorSpec{40000, 400, ErrKeyBindField, "invalid field value"}
)

var errorDefaults = map[string]string{
	ErrKeyBadRequest:   ErrSpecBadRequest.DefaultMessage,
	ErrKeyUnauthorized: ErrSpecUnauthorized.DefaultMessage,
	ErrKeyForbidden:    ErrSpecForbidden.DefaultMessage,
	ErrKeyNotFound:     ErrSpecNotFound.DefaultMessage,
	ErrKeyConflict:     ErrSpecConflict.DefaultMessage,
	ErrKeyInternal:     ErrSpecInternal.DefaultMessage,
	ErrKeyRequestNil:   ErrSpecRequestNil.DefaultMessage,
	ErrKeyServiceNF:    ErrSpecServiceNotFound.DefaultMessage,
	ErrKeyBindTarget:   ErrSpecBindTarget.DefaultMessage,
	ErrKeyBindField:    ErrSpecBindField.DefaultMessage,
}

// ErrorDefaultMessage 返回消息键对应的默认英文文案。
func ErrorDefaultMessage(key string) string {
	return errorDefaults[key]
}

// NewAppErrorSpec 按错误码定义创建错误。
func NewAppErrorSpec(spec ErrorSpec, args ...any) *AppError {
	return &AppError{
		Code:       spec.Code,
		HTTPStatus: spec.HTTPStatus,
		Key:        spec.Key,
		Args:       args,
		Message:    spec.DefaultMessage,
	}
}

// WrapAppErrorSpec 按错误码定义包装底层错误。
func WrapAppErrorSpec(cause error, spec ErrorSpec, args ...any) *AppError {
	err := NewAppErrorSpec(spec, args...)
	err.Cause = cause
	return err
}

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
