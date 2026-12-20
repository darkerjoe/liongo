// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC 请求上下文
// +----------------------------------------------------------------------

package mvc

import (
	"encoding/json"
	"fmt"
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"reflect"
	"strconv"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/mvc/view"
)

// Context 控制器上下文
type Context struct {
	Request  api.Request
	Response api.Response
	// Args 是三段前缀之后的路径参数, 如 /en/order/list/2026 的 ["2026"]
	Args []string

	viewer   view.View
	validate core.Validate
}

// Arg 返回第 i 个路径参数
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

// Bind 把请求参数绑定到结构体(支持 string/int/uint/float/bool 与 json tag)
func (c *Context) Bind(dst any) error {
	if dst == nil {
		return core.NewAppErrorSpec(core.ErrSpecBindTarget)
	}
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Ptr || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return core.NewAppErrorSpec(core.ErrSpecBindTarget)
	}
	params := c.Request.LawParams()
	structValue := rv.Elem()
	structType := structValue.Type()
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		if field.PkgPath != "" {
			continue // 非导出字段
		}
		name := field.Name
		if tag := field.Tag.Get("json"); tag != "" {
			if part := strings.Split(tag, ",")[0]; part != "" && part != "-" {
				name = part
			}
		}
		raw, ok := params[name]
		if !ok {
			continue
		}
		text := firstValue(raw)
		if err := setField(structValue.Field(i), text); err != nil {
			return core.WrapAppErrorSpec(
				fmt.Errorf("mvc: bind field %s: %w", field.Name, err),
				core.ErrSpecBindField,
				field.Name,
			)
		}
	}
	return nil
}

// Validate 使用注入的校验器校验结构体
func (c *Context) Validate(dst any) map[string][]string {
	if c.validate == nil {
		return nil
	}
	return c.validate.Struct(dst)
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

// Render 使用当前视图渲染指定模板
func (c *Context) Render(name string, data any) error {
	if c.viewer == nil {
		return fmt.Errorf("mvc: view is not configured")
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

// firstValue 从 []string/any 中取第一个值
func firstValue(value any) string {
	switch v := value.(type) {
	case []string:
		if len(v) > 0 {
			return v[0]
		}
	case []any:
		if len(v) > 0 {
			return fmt.Sprint(v[0])
		}
	case string:
		return v
	}
	return fmt.Sprint(value)
}

// setField 按字段类型转换并赋值
func setField(field reflect.Value, text string) error {
	if !field.CanSet() {
		return nil
	}
	switch field.Kind() {
	case reflect.String:
		field.SetString(text)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		number, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(number)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		number, err := strconv.ParseUint(strings.TrimSpace(text), 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(number)
	case reflect.Float32, reflect.Float64:
		number, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err != nil {
			return err
		}
		field.SetFloat(number)
	case reflect.Bool:
		flag, err := strconv.ParseBool(strings.TrimSpace(text))
		if err != nil {
			return err
		}
		field.SetBool(flag)
	}
	return nil
}
