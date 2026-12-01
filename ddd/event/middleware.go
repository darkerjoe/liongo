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
package event

type Middleware interface {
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

// EventMiddlewareBase 领域事件中间件父类
// type EventMiddlewareBase struct {
// 	Name string  // 中间件名称, 必须与中间件结构类名称一致
// 	Desc string  // 中间件简介
// }
// 实现接口方法: 返回中间件名称
// func(emb *EventMiddlewareBase) GetName() string {
// 	return emb.Name
// }
// 实现接口方法: 返回中间件简介
// func(emb *EventMiddlewareBase) GetDesc() string {
// 	return emb.Desc
// }
