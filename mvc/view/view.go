// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: View 契约与通用写出辅助
// +----------------------------------------------------------------------

package view

import (
	"fmt"
	"github.com/darkerjoe/liongo/internal/entry/api"
)

// View 视图渲染接口
// name 是模板名(JSON 视图忽略), data 是控制器返回的数据
type View interface {
	Render(req api.Request, res api.Response, name string, data any) error
}

// ErrorRenderer 可选: 统一错误页/错误 JSON
type ErrorRenderer interface {
	RenderError(req api.Request, res api.Response, status int, message string) error
}

// ErrorDetailRenderer 可选: 在统一错误响应中携带字段级校验错误等结构化详情。
type ErrorDetailRenderer interface {
	RenderErrorDetail(req api.Request, res api.Response, status int, message string, details any) error
}

// write 统一写出 header/status/body
func write(res api.Response, status int, contentType, body string) error {
	res.SetHeaders("Content-Type", contentType)
	res.SetCode(status)
	res.SetData(body)
	return res.Send()
}

// statusMessage 取状态码对应文案
func statusMessage(status int) string {
	switch status {
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 406:
		return "Not Acceptable"
	case 409:
		return "Conflict"
	case 413:
		return "Request Entity Too Large"
	case 415:
		return "Unsupported Media Type"
	case 422:
		return "Unprocessable Entity"
	case 429:
		return "Too Many Requests"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	}
	return fmt.Sprintf("HTTP %d", status)
}
