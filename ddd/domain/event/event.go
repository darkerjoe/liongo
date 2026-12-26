// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: framework ddd domain event core
// +----------------------------------------------------------------------
package event

import (
	"fmt"
	"time"
)

// 主体-entity/动作-action/环境-env
type Event interface {
	// 为了减少反射操作而新增 Name/Title 方法(属性也增加两个)
	// 领域事件名称必须与结构类名一致
	// 请使用简短的描述作为领域事件简介
	// GetName 返回领域事件名称.
	GetName() string
	// GetDesc 返回领域事件简介.
	// returan domain event description.
	GetDesc() string
	// GetAttr 返回领域事件持有的实体数据
	// 实体数据为 any 类型, 是一个实体的属性集合结构体, 使用时 assert 即可
	// 不传整个领域实体, 是防止在外部修改实体的数据状态
	// 领域事件不可修改领域实体状态
	GetAttr() any
	// GetOccurredOn 返回领域事件发生时间
	// 该时间具有原子性, 是一个已经过去的时间, 任何时候都不可更改
	GetOccurredOn() time.Time
}

// 事件主体
type EventEntity struct {
	Id string
}

// 事件动作
type EventAction struct{}

// 事件环境
type EventEnv struct {
	Location   string // temp
	Condition  string // temp
	OccurredOn time.Time
}

// ----- 注册组件
// EventFactory 工厂函数类型：接收配置，返回组件实例
type EventFactory func() (Event, error)

// viewStore 组件注册存储
var eventStore = make(map[string]EventFactory)

// RegisterEvent 注册组件
func RegisterEvent(name string, factory EventFactory) {
	eventStore[name] = factory
}

// NewView 选择组件并返回实例化对象
func NewEvent(name string) (Event, error) {
	if fn, ok := eventStore[name]; ok {
		return fn()
	}
	return nil, fmt.Errorf("the Event component %s not found", name)
}
