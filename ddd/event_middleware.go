// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: EventMiddleware 领域事件中间件
// +----------------------------------------------------------------------
package ddd

type EventMiddleware interface {
	// GetName 返回中间件名称
	// 中间件名称与领域事件名称要求一样, 必须与结构体类的名称一致
	// GetName() string
	// GetDesc 返回中间件简介
	// 一段简短的介绍该中间件用途的文字
	// GetDesc() string
	// Run 领域事件中间件入口方法
	// 所有操作都从该入口开始, 从 End 方法结束
	Run(event Event) error
	// End 领域事件中间件结束方法
	// 释放/关闭文件流或句柄等操作
	End() error
}
