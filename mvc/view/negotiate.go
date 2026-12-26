// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 内容协商视图(JSON / HTML)
// +----------------------------------------------------------------------

package view

import (
	"encoding/json"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"strings"

	"github.com/darkerjoe/liongo/core"
)

// Negotiator 按后缀/Accept 选择 JSON 或 HTML
type Negotiator struct {
	JSON View
	HTML View
}

// NewNegotiator 创建协商视图, jsonView 必填
func NewNegotiator(jsonView, htmlView View) *Negotiator {
	return &Negotiator{JSON: jsonView, HTML: htmlView}
}

// Render 选择视图并渲染
func (n *Negotiator) Render(req api.Request, res api.Response, name string, data any) error {
	if n.choose(req) == n.HTML && n.HTML != nil {
		return n.HTML.Render(req, res, name, data)
	}
	return n.JSON.Render(req, res, name, data)
}

// RenderErrorDetail 按协商结果输出带字段详情的错误。
func (n *Negotiator) RenderErrorDetail(req api.Request, res api.Response, status int, message string, details any) error {
	target := n.JSON
	if n.choose(req) == n.HTML && n.HTML != nil {
		target = n.HTML
	}
	if renderer, ok := target.(ErrorDetailRenderer); ok {
		return renderer.RenderErrorDetail(req, res, status, message, details)
	}
	if renderer, ok := target.(ErrorRenderer); ok {
		return renderer.RenderError(req, res, status, message)
	}
	return n.RenderError(req, res, status, message)
}

// RenderError 按协商结果输出错误
func (n *Negotiator) RenderError(req api.Request, res api.Response, status int, message string) error {
	target := n.JSON
	if n.choose(req) == n.HTML && n.HTML != nil {
		target = n.HTML
	}
	if renderer, ok := target.(ErrorRenderer); ok {
		return renderer.RenderError(req, res, status, message)
	}
	if WantsJSON(req) {
		payload, err := json.Marshal(core.Envelope{
			Code:    status * 100,
			Message: message,
			Data:    nil,
			TraceID: api.TraceID(req),
		})
		if err != nil {
			return err
		}
		return write(res, status, "application/json; charset=utf-8", string(payload))
	}
	return write(res, status, "text/plain; charset=utf-8", message)
}

func (n *Negotiator) choose(req api.Request) View {
	if n.HTML == nil {
		return n.JSON
	}
	switch strings.ToLower(req.UrlSuffix()) {
	case "json":
		return n.JSON
	case "html", "htm":
		return n.HTML
	}
	accept := ""
	if headers := req.Header()["Accept"]; len(headers) > 0 {
		accept = strings.ToLower(headers[0])
	}
	if strings.Contains(accept, "text/html") {
		return n.HTML
	}
	return n.JSON
}

// WantsJSON 判断请求是否期望 JSON
func WantsJSON(req api.Request) bool {
	if strings.EqualFold(req.UrlSuffix(), "json") {
		return true
	}
	headers := req.Header()["Accept"]
	if len(headers) == 0 {
		return false
	}
	accept := strings.ToLower(headers[0])
	if strings.Contains(accept, "text/html") {
		return false
	}
	return strings.Contains(accept, "application/json")
}
