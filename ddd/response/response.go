// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 统一响应信封
// +----------------------------------------------------------------------
package response

import (
	"net/http"

	"github.com/darkerjoe/liongo/core"
)

// PageMeta 分页元信息
type PageMeta struct {
	Page  int   `json:"page"`
	Size  int   `json:"size"`
	Total int64 `json:"total"`
	Pages int   `json:"pages"`
}

// Envelope 统一响应
type Envelope struct {
	Code    int       `json:"code"`
	Message string    `json:"message"`
	Data    any       `json:"data"`
	Meta    *PageMeta `json:"meta,omitempty"`
	TraceID string    `json:"trace_id,omitempty"`
}

// Success 成功响应
func Success(data any) Envelope {
	return Envelope{Code: 0, Message: "ok", Data: data}
}

// WithPage 分页成功响应
func WithPage(items any, total int64, page, size int) Envelope {
	env := Success(items)
	env.Meta = NewPageMeta(total, page, size)
	return env
}

// NewPageMeta 创建分页元信息
func NewPageMeta(total int64, page, size int) *PageMeta {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	pages := 0
	if total > 0 {
		pages = int((total + int64(size) - 1) / int64(size))
	}
	return &PageMeta{Page: page, Size: size, Total: total, Pages: pages}
}

// Fail 从错误生成响应; 非 AppError 不向外暴露细节
func Fail(err error) (Envelope, int) {
	if appErr, ok := core.AsAppError(err); ok {
		status := appErr.HTTPStatus
		if status <= 0 {
			status = http.StatusInternalServerError
		}
		return Envelope{Code: appErr.Code, Message: appErr.Message}, status
	}
	return Envelope{Code: 50000, Message: "internal server error"}, http.StatusInternalServerError
}

// Write 写出响应
func Write(res core.Response, env Envelope, status int) error {
	if res == nil {
		return nil
	}
	res.SetHeaders("Content-Type", "application/json; charset=utf-8")
	res.SetCode(status)
	res.SetData(env)
	return res.Send()
}
