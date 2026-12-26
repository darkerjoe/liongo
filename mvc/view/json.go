// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: JSON 视图(默认)
// +----------------------------------------------------------------------

package view

import (
	"encoding/json"
	"github.com/darkerjoe/liongo/internal/entry/api"

	"github.com/darkerjoe/liongo/core"
)

// JSON JSON 视图
type JSON struct {
	// Envelope 是否包装为 {code,message,data}
	Envelope bool
	// Pretty 是否缩进输出
	Pretty bool
}

// NewJSON 创建默认 JSON 视图(带信封)
func NewJSON() *JSON {
	return &JSON{Envelope: true}
}

// Render 输出成功响应
func (j *JSON) Render(req api.Request, res api.Response, name string, data any) error {
	body := data
	if j.Envelope {
		env := core.Envelope{Code: 0, Message: "ok", Data: data, TraceID: api.TraceID(req)}
		switch page := data.(type) {
		case core.PageData:
			env.Data = page.Items
			env.Meta = page.Meta
		case *core.PageData:
			env.Data = page.Items
			env.Meta = page.Meta
		}
		body = env
	}
	return j.writeJSON(res, 200, body)
}

// RenderError 输出错误响应
func (j *JSON) RenderError(req api.Request, res api.Response, status int, message string) error {
	return j.RenderErrorDetail(req, res, status, message, nil)
}

// RenderErrorDetail 输出带字段详情的错误响应。
func (j *JSON) RenderErrorDetail(req api.Request, res api.Response, status int, message string, details any) error {
	if message == "" {
		message = statusMessage(status)
	}
	body := core.Envelope{Code: status * 100, Message: message, Data: details, TraceID: api.TraceID(req)}
	return j.writeJSON(res, status, body)
}

func (j *JSON) writeJSON(res api.Response, status int, body any) error {
	var payload []byte
	var err error
	if j.Pretty {
		payload, err = json.MarshalIndent(body, "", "  ")
	} else {
		payload, err = json.Marshal(body)
	}
	if err != nil {
		return err
	}
	return write(res, status, "application/json; charset=utf-8", string(payload))
}
