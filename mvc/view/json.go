// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: JSON 视图(默认)
// +----------------------------------------------------------------------
package view

import (
	"encoding/json"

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
func (j *JSON) Render(req core.Request, res core.Response, name string, data any) error {
	body := data
	if j.Envelope {
		body = map[string]any{"code": 0, "message": "ok", "data": data}
	}
	return j.writeJSON(res, 200, body)
}

// RenderError 输出错误响应
func (j *JSON) RenderError(req core.Request, res core.Response, status int, message string) error {
	if message == "" {
		message = statusMessage(status)
	}
	body := map[string]any{"code": status * 100, "message": message, "data": nil}
	return j.writeJSON(res, status, body)
}

func (j *JSON) writeJSON(res core.Response, status int, body any) error {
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
