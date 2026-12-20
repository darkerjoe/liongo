// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: text
// +----------------------------------------------------------------------
package response

import (
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
)

type text struct {
	base
}

// 架构函数
func NewText(request api.Request, config map[string]any) *text {
	ins := &text{}

	// 初始化
	ins.initialize(request)
	// 注册子类
	ins.registerSubclass(ins)
	// 内容类型必须在 Send() 写状态码之前进入响应头
	ins.contentType("text/plain; charset=utf-8")

	return ins
}

// Write 实现写入响应方法
func (t *text) Write() error {
	return writeAny(t.request.RW(), t.Data())
}
