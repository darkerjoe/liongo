// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC request context
// +----------------------------------------------------------------------
package mvc

import (
	"encoding/json"
	"fmt"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"github.com/darkerjoe/liongo/mvc/view"
)

// Context 控制器上下文
type Context struct {
	Request  api.Request
	Response api.Response
	// Args 是三段前缀之后的路由参数；如 /en/order/list/2026 的 ["2026"]
	Args []string

	// Controller, Action and Route describe the resolved target.
	Controller string
	Action     string
	Route      string
	// Template is the default template name for plain-data action results.
	Template string
	// Principal is set by Security.Authenticate.
	Principal any
	// Session is set by Security.Session when the application enables sessions.
	Session core.Session

	values map[string]any

	viewer   view.View
	validate core.Validate
}

// Arg 返回第 i 个路由参数
func (c *Context) Arg(index int) string {
	if index < 0 || index >= len(c.Args) {
		return ""
	}
	return c.Args[index]
}

// Query 读取 URL query
func (c *Context) Query(key string) string {
	return c.Request.HR().URL.Query().Get(key)
}

// Input 依次从路由参数、query、form/body 中取第一个值
func (c *Context) Input(key string) string {
	if value, ok := c.Request.Param(key); ok {
		return value
	}
	if value := c.Query(key); value != "" {
		return value
	}
	if values, ok := c.Request.LawParams()[key]; ok {
		if list, ok := values.([]string); ok && len(list) > 0 {
			return list[0]
		}
	}
	return ""
}

// Set stores a request-scoped value for middleware, guards and controllers.
func (c *Context) Set(key string, value any) {
	if c.values == nil {
		c.values = make(map[string]any)
	}
	c.values[key] = value
}

// Get reads a request-scoped value.
func (c *Context) Get(key string) (any, bool) {
	if c == nil || c.values == nil {
		return nil, false
	}
	value, ok := c.values[key]
	return value, ok
}

// JSON 直接输出 JSON
func (c *Context) JSON(status int, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}
	c.Response.SetHeaders("Content-Type", "application/json; charset=utf-8")
	c.Response.SetCode(status)
	c.Response.SetData(string(payload))
	return c.Response.Send()
}

// Render 使用当前视图渲染指定模板。name 为空时使用上下文默认模板。
func (c *Context) Render(name string, data any) error {
	if c.viewer == nil {
		return fmt.Errorf("mvc: view is not configured")
	}
	if name == "" {
		name = c.Template
	}
	if name == "" {
		name = c.Controller + "/" + c.Action
	}
	return c.viewer.Render(c.Request, c.Response, name, data)
}

// Redirect 重定向
func (c *Context) Redirect(url string, code int) error {
	if code == 0 {
		code = 302
	}
	c.Response.SetHeaders("Location", url)
	c.Response.SetCode(code)
	return c.Response.Send()
}
