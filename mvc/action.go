// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC 动作结果类型
// +----------------------------------------------------------------------

package mvc

import "errors"

// ErrHandled 表示响应已由控制器/钩子写出, Dispatcher 不再渲染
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
