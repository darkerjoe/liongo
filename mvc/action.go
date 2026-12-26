// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC action contracts and result types
// +----------------------------------------------------------------------
package mvc

import (
	"errors"
	"fmt"
)

// ErrHandled 表示响应已由控制器/钩子写出，Dispatcher 不再渲染
var ErrHandled = errors.New("mvc: response already handled")

// ViewData 显式指定模板与数据
type ViewData struct {
	Template string
	Data     any
}

// Redirect 重定向结果
type Redirect struct {
	URL  string
	Code int
}

// NoContent 204 结果
type NoContent struct{}

// ActionSpec declares constraints and middleware for one controller action.
type ActionSpec struct {
	// Methods limits the HTTP methods allowed for the action. Empty allows all.
	Methods []string
	// ContentTypes limits request Content-Type values. Empty allows all.
	ContentTypes []string
	// Template is the default template name for actions returning plain data.
	Template string
	// Guards run before the action's Before hook.
	Guards []Guard
	// Middleware wraps the action invocation.
	Middleware []ActionMiddleware
}

func (s ActionSpec) String() string {
	return fmt.Sprintf("methods=%v content_types=%v template=%q", s.Methods, s.ContentTypes, s.Template)
}
