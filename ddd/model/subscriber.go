// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Subscriber 事件订阅器接口
// +----------------------------------------------------------------------
package model

import (
	"fmt"

	"github.com/darkerjoe/liongo/v8/ddd/event"
)

type Subscriber interface {
	// 返回订阅器名称
	GetName() string
	// 返回订阅器简介
	GetDesc() string
	// 领域事件订阅器入口
	Handler(event event.Event) error
}

// ----- 注册组件
// SubscriberFactory 工厂函数类型：接收配置，返回组件实例
type SubscriberFactory func() (event.Event, error)

// subscriberStore 组件注册存储
var subscriberStore = make(map[string]SubscriberFactory)

// RegisterSubscriber 注册组件
func RegisterSubscriber(name string, factory SubscriberFactory) {
	subscriberStore[name] = factory
}

// NewSubscriber 选择组件并返回实例化对象
func NewSubscriber(name string) (event.Event, error) {
	if fn, ok := subscriberStore[name]; ok {
		return fn()
	}
	return nil, fmt.Errorf("the Event component %s not found", name)
}

// SubscriberBase 领域事件订阅器父类
type SubscriberBase struct {
	Name string // 订阅器名称, 必须与订阅器结构类名称一致
	Desc string // 订阅器简介
}

// 实现接口方法: 返回订阅器名称
func (sb *SubscriberBase) GetName() string {
	return sb.Name
}

// 实现接口方法: 返回订阅器简介
func (sb *SubscriberBase) GetDesc() string {
	return sb.Desc
}
