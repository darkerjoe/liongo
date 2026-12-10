// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 句柄/处理器定义文件
// +----------------------------------------------------------------------
package apientry

// Handler 用户业务逻辑入口
type Handler func(request Request, response Response)

// Middleware 用户业务逻辑中间件
type Middleware func(Handler) Handler

// AspectHandler 切面函数类型
type AspectHandler func(next Handler) Handler
