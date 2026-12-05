// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 统一应用错误模型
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
