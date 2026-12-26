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
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"github.com/darkerjoe/liongo/mvc/view"
)

var timeType = reflect.TypeOf(time.Time{})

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

// Bind 把请求参数绑定到结构体。JSON body 支持嵌套结构、slice/map、time.Time
// 等 encoding/json 类型；query/form 支持基础类型、time.Time、slice 和指针。
func (c *Context) Bind(dst any) error {
	contentType := strings.ToLower(strings.TrimSpace(c.Request.HR().Header.Get("Content-Type")))
	return c.bind(dst, strings.HasPrefix(contentType, "application/json"))
}

// BindJSON binds a JSON body to dst.
func (c *Context) BindJSON(dst any) error {
	return c.bind(dst, true)
}

// BindForm binds query/form parameters to dst.
func (c *Context) BindForm(dst any) error {
	return c.bind(dst, false)
}

func (c *Context) bind(dst any, jsonBody bool) error {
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
			continue
		}
		name, skip := bindFieldName(field)
		if skip {
			continue
		}
		raw, ok := params[name]
		if !ok {
			continue
		}
		fieldValue := structValue.Field(i)
		var err error
		if jsonBody {
			err = setJSONField(fieldValue, raw)
		} else {
			err = setFormField(fieldValue, raw)
		}
		if err != nil {
			return core.WrapAppErrorSpec(
				fmt.Errorf("mvc: bind field %s: %w", field.Name, err),
				core.ErrSpecBindField,
				field.Name,
			)
		}
	}
	return nil
}

func bindFieldName(field reflect.StructField) (string, bool) {
	for _, tagName := range []string{"json", "form"} {
		if tag, ok := field.Tag.Lookup(tagName); ok {
			part := strings.Split(tag, ",")[0]
			if part == "-" {
				return "", true
			}
			if part != "" {
				return part, false
			}
		}
	}
	return field.Name, false
}

func setJSONField(field reflect.Value, raw any) error {
	text := firstValue(raw)
	if !field.CanSet() {
		return nil
	}
	if field.Kind() == reflect.String {
		field.SetString(text)
		return nil
	}
	if field.CanAddr() {
		if unmarshaler, ok := field.Addr().Interface().(interface{ UnmarshalText([]byte) error }); ok {
			if err := unmarshaler.UnmarshalText([]byte(text)); err == nil {
				return nil
			}
		}
	}
	if text == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(text), field.Addr().Interface()); err == nil {
		return nil
	}
	return setScalarField(field, text)
}

func setFormField(field reflect.Value, raw any) error {
	if !field.CanSet() {
		return nil
	}
	if field.Kind() == reflect.Ptr {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}
		return setFormField(field.Elem(), raw)
	}
	if field.Type() == timeType {
		return setScalarField(field, firstValue(raw))
	}
	switch field.Kind() {
	case reflect.Slice:
		values, ok := raw.([]string)
		if !ok {
			values = []string{firstValue(raw)}
		}
		if field.Type().Elem().Kind() == reflect.String {
			field.Set(reflect.ValueOf(append([]string(nil), values...)))
			return nil
		}
		if len(values) == 1 {
			text := strings.TrimSpace(values[0])
			if strings.HasPrefix(text, "[") {
				return json.Unmarshal([]byte(text), field.Addr().Interface())
			}
		}
		slice := reflect.MakeSlice(field.Type(), len(values), len(values))
		for index, value := range values {
			if err := setScalarField(slice.Index(index), value); err != nil {
				return err
			}
		}
		field.Set(slice)
		return nil
	case reflect.Struct, reflect.Map:
		text := firstValue(raw)
		if strings.HasPrefix(strings.TrimSpace(text), "{") || strings.HasPrefix(strings.TrimSpace(text), "[") {
			return json.Unmarshal([]byte(text), field.Addr().Interface())
		}
		return fmt.Errorf("unsupported form type %s", field.Type())
	default:
		return setScalarField(field, firstValue(raw))
	}
}

func setScalarField(field reflect.Value, text string) error {
	if !field.CanSet() {
		return nil
	}
	if field.Kind() == reflect.String {
		field.SetString(text)
		return nil
	}
	if field.Type() == reflect.TypeOf(time.Time{}) {
		if field.CanAddr() {
			if unmarshaler, ok := field.Addr().Interface().(interface{ UnmarshalText([]byte) error }); ok {
				return unmarshaler.UnmarshalText([]byte(strings.TrimSpace(text)))
			}
		}
	}
	switch field.Kind() {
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

// BindAndValidate binds and then validates dst, returning field errors as a
// mvc.ValidationError (rendered as HTTP 422 with field details).
func (c *Context) BindAndValidate(dst any) error {
	if err := c.Bind(dst); err != nil {
		return err
	}
	fields := c.Validate(dst)
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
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
