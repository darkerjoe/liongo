// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Client 客户端服务接口
// +----------------------------------------------------------------------
package service

import (
	"io"

	"github.com/darkerjoe/liongo/ddd/model"
)

type Client interface {
	// 应用服务入口
	Handler(parames map[string]any) Client
	// 间调服务入口
	Execute(parames map[string]any) (entity model.Entity, err error)
	// 返回执行结果
	Render() map[string]any
	// 写出执行结果
	Writer(w io.Writer) error
}
