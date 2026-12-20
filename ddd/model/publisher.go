// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Publisher 领域事件发布器组件
// +----------------------------------------------------------------------
package model

import (
	"errors"
	"fmt"
	"sync"

	"github.com/darkerjoe/liongo/v8/ddd/event"
)

type Publisher interface {
	// Publish 发布领域事件
	// 1. 遍历所有中间件并执行,例如`领域事件持久化`/`领域事件推送到消息中间件(RabbitMQ)`等
	// 2. 遍历所有可能的订阅者，确定它们是否对发布的领域事件感兴趣
	//    IsSubscribedTo = true
	// 3. 如果是，则调用订阅服务器的`handle`入口方法进行处理
	// @param realizer IPublisher 接口具体实现类
	// @param event    string     领域事件名称
	// @return error
	// Publish(entity Entity, event Event) error
	Publish(entity Entity) []error
}

// 领域事件发布器路由
type PublisherRoute struct {
	Event      event.Event        // 领域事件
	EventWM    []event.Middleware // 领域事件中间件
	Subscriber []Subscriber       // 领域事件发布器
}

// ----- 注册组件
// PublisherFactory 工厂函数类型：接收配置，返回组件实例
type PublisherFactory func() (event.Event, error)

// publisherStore 组件注册存储
var publisherStore = make(map[string]PublisherFactory)

// RegisterPublisher 注册组件
func RegisterPublisher(name string, factory PublisherFactory) {
	publisherStore[name] = factory
}

// NewView 选择组件并返回实例化对象
func NewPublisher(name string) (event.Event, error) {
	if fn, ok := publisherStore[name]; ok {
		return fn()
	}
	return nil, fmt.Errorf("the Event component %s not found", name)
}

type PublisherBase struct {
	mu     sync.RWMutex // 并发安全锁
	Routes []PublisherRoute
}

// 发布领域事件
// 锁只保护 Routes 快照, 回调在锁外执行, 避免订阅者内再发布导致死锁
func (pf *PublisherBase) Publish(entity Entity) []error {
	pf.mu.RLock()
	routes := make([]PublisherRoute, len(pf.Routes))
	copy(routes, pf.Routes)
	pf.mu.RUnlock()

	var _errors []error
	if len(routes) == 0 {
		_errors = append(_errors, errors.New("publisher routes is empty"))
		return _errors
	}
	events := entity.GetEvents()
	if len(events) == 0 {
		_errors = append(_errors, errors.New("there are no domain events available for publication"))
		return _errors
	}
	// 循环取出领域事件(切片保序)
	for _, currentEvent := range events {
		// 循环对比发布器路由匹配
		for _, route := range routes {
			if currentEvent.GetName() != route.Event.GetName() {
				continue
			}
			// 1. 遍历领域事件中间件并执行, 无论成败都要 End 释放资源
			for _, emw := range route.EventWM {
				if err := emw.Run(currentEvent); err != nil {
					_errors = append(_errors, err)
				}
				if err := emw.End(); err != nil {
					_errors = append(_errors, err)
				}
			}
			// 2. 遍历领域事件订阅器并执行
			for _, esb := range route.Subscriber {
				if err := esb.Handler(currentEvent); err != nil {
					_errors = append(_errors, err)
				}
			}
		}
	}

	if len(_errors) > 0 {
		return _errors
	}
	return nil
}
