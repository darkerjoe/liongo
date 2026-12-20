// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 统一响应信封
// +----------------------------------------------------------------------

package response

import (
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"net/http"

	"github.com/darkerjoe/liongo/v8/core"
)

// Success 成功响应
func Success(data any) core.Envelope {
	return core.Envelope{Code: 0, Message: "ok", Data: data}
}

// WithPage 分页成功响应
func WithPage(items any, total int64, page, size int) core.Envelope {
	env := Success(items)
	env.Meta = core.NewPageMeta(total, page, size)
	return env
}

// NewPageMeta 创建分页元信息（保留在 ddd/response 便于调用方迁移）
func NewPageMeta(total int64, page, size int) *core.PageMeta {
	return core.NewPageMeta(total, page, size)
}

// Fail 从错误生成响应; 非 AppError 不向外暴露细节
func Fail(err error) (core.Envelope, int) {
	return FailFor(nil, "", err)
}

// FailFor 按语言生成错误响应。
func FailFor(lang core.Lang, locale string, err error) (core.Envelope, int) {
	if appErr, ok := core.AsAppError(err); ok {
		status := appErr.HTTPStatus
		if status <= 0 {
			status = http.StatusInternalServerError
		}
		message := core.ErrorMessage(lang, locale, err)
		if status >= http.StatusInternalServerError {
			message = core.TranslateKey(lang, locale, core.ErrKeyInternal, "internal server error")
		}
		return core.Envelope{Code: appErr.Code, Message: message}, status
	}
	return core.Envelope{
		Code:    50000,
		Message: core.TranslateKey(lang, locale, core.ErrKeyInternal, "internal server error"),
	}, http.StatusInternalServerError
}

// Write 写出响应
func Write(res api.Response, env core.Envelope, status int) error {
	if res == nil {
		return nil
	}
	res.SetHeaders("Content-Type", "application/json; charset=utf-8")
	res.SetCode(status)
	res.SetData(env)
	return res.Send()
}
