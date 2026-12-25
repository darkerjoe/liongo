// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Entity 领域实体接口
// +----------------------------------------------------------------------
package model

import (
	"errors"
	"reflect"

	"github.com/darkerjoe/liongo/ddd/event"
)

type Entity interface {
	// 返回领域实体属性集合
	GetEntityAttr() map[string]any
	// 返回领域事件记录集合
	// 切片保序, 允许同名事件多次记录
	GetEvents() []event.Event
	// 清除事件记录集合
	ClearEvents()
	// 返回当前领域事件发布器实例
	GetPublisher() Publisher
	// GetVersion 返回根的版本，用于事件元数据与乐观并发.
	GetVersion() int64
	// SetVersion 设置根的版本.
	SetVersion(version int64)
	// 记录和发布领域事件
	RecordAndPublisherEvent(self Entity, event event.Event, isPublish bool) error
	// // 取得当前领域事件订阅器
	// GetSubscriber() ISubscriber
	// 创建新的 EntityId 实例
	// 返回新的 EntityId 实例, 错误时 bool 返回值为 false
	NewEntityId() (EntityId, bool)
	// 生成旧的 EntityId 实例
	// 返回根据 id 生成的 EntityId 实例, 错误时 bool 返回值为 false
	InsEntityId(id string) (EntityId, bool)
	// 返回领域实体唯一标识实例
	GetEntityId() EntityId
	// 返回领域实体标识字串（uuid）
	GetEntityIdString() string
}
type EntityBase struct {
	// abstract   ddd.EntityAbstract
	EntityAttr map[string]any
	EntityId   EntityId
	Events     []event.Event
	Publisher  Publisher
	Version    int64
}

// 结构体初始化方法
func (eb *EntityBase) Initialize(attr map[string]any, publisher Publisher) {
	eb.EntityAttr = make(map[string]any)
	eb.Events = make([]event.Event, 0)
	eb.EntityAttr = attr
	eb.Publisher = publisher
	eb.Version = 0
}

// GetEntityAttr() 返回领域实体属性集合
func (eb *EntityBase) GetEntityAttr() map[string]any {
	return eb.EntityAttr
}

// 实现接口方法: 返回领域事件记录集合
func (eb *EntityBase) GetEvents() []event.Event {
	return eb.Events
}

// 实现接口方法: 清除事件记录集合
func (eb *EntityBase) ClearEvents() {
	eb.Events = make([]event.Event, 0)
}

// 实现接口方法: 返回当前领域事件发布器实例
func (eb *EntityBase) GetPublisher() Publisher {
	return eb.Publisher
}

// GetVersion returns the root version used in event metadata.
func (eb *EntityBase) GetVersion() int64 {
	return eb.Version
}

// SetVersion sets the root version.
func (eb *EntityBase) SetVersion(version int64) {
	eb.Version = version
}

// 创建新的 EntityId 实例，并绑定到当前实体
func (eb *EntityBase) NewEntityId() (EntityId, bool) {
	entityID, ok := EntityIdStatic("")
	if ok {
		eb.EntityId = entityID
	}
	return entityID, ok
}

// 生成 EntityId 实例，并绑定到当前实体
func (eb *EntityBase) InsEntityId(id string) (EntityId, bool) {
	entityID, ok := EntityIdStatic(id)
	if ok {
		eb.EntityId = entityID
	}
	return entityID, ok
}

// 实现接口方法: 返回领域实体唯一标识实例
func (eb *EntityBase) GetEntityId() EntityId {
	return eb.EntityId
}

// 实现接口方法: 返回领域实体标识字串（uuid）
func (eb *EntityBase) GetEntityIdString() string {
	return eb.GetEntityId().GetId()
}

// 实现接口方法: 记录和发布领域事件
func (eb *EntityBase) RecordAndPublisherEvent(self Entity, event event.Event, isPublish bool) error {
	if self == nil {
		return errors.New("entity is nil")
	}
	selfValue := reflect.ValueOf(self)
	if selfValue.Kind() != reflect.Ptr || selfValue.IsNil() {
		return errors.New("entity must be a non-nil pointer")
	}
	// 1. ---------- 领域实体回调 ----------
	// 回调方法名称
	callbackMethod := "Apply" + event.GetName()
	// 反射取得实现对象值类型
	callbackCall := selfValue.MethodByName(callbackMethod)
	// 判断是否可调用
	if callbackCall.IsValid() {
		// 执行回调实体方法
		callbackCall.Call([]reflect.Value{reflect.ValueOf(event)})
	}

	// 2. ---------- 记录领域事件 ----------
	// 追加到切片: 同名事件可以多次记录, 发布时按顺序处理
	eb.Events = append(eb.Events, event)

	// 3. ---------- 发布领域事件 ----------
	if isPublish {
		if eb.Publisher == nil {
			// 来一些抢救计划?
			return errors.New("the EventPublisher not initialized")
		}
		if errs := eb.Publisher.Publish(self); len(errs) != 0 {
			// 来一些抢救计划?
			// return err
			var errToStr string
			for _, err := range errs {
				errToStr = errToStr + err.Error()
			}
			return errors.New(errToStr)
		}
		// 发布成功后清理, 避免下一次发布重放历史事件
		eb.ClearEvents()
	}

	return nil
}
