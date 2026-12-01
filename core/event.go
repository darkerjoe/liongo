// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Event 事件接口
// +----------------------------------------------------------------------
package core

import "time"

type Event interface {
	// GetName 返回领域事件名称.
	Name() string
	// GetDesc 返回领域事件简介.
	// returan domain event description.
	Desc() string
	// GetOccurredOn 返回领域事件发生时间
	// 该时间具有原子性, 是一个已经过去的时间, 任何时候都不可更改
	OccurredOn() time.Time
}
