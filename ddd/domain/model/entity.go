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
	"fmt"
	"reflect"

	"github.com/darkerjoe/liongo/ddd/domain/event"
)

type Entity interface {
	// 返回领域实体属性集合
	GetEntityAttr() map[string]any
	// 返回领域事件记录集合
	// 切片保序, 允许同名事件多次记录
	GetEvents() []event.Event
	// 清除事件记录集合
	ClearEvents()
	// GetVersion 返回根的版本，用于事件元数据与乐观并发.
	GetVersion() int64
	// SetVersion 设置根的版本.
	SetVersion(version int64)
	// RecordEvent 仅记录领域事件并执行 Apply 回调；不直接发布事件。
	RecordEvent(self Entity, event event.Event) error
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
	Version    int64
}

// 结构体初始化方法
func (eb *EntityBase) Initialize(attr map[string]any) {
	eb.EntityAttr = make(map[string]any)
	eb.Events = make([]event.Event, 0)
	eb.EntityAttr = attr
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
func (eb *EntityBase) RecordEvent(self Entity, ev event.Event) error {
	if self == nil {
		return errors.New("entity is nil")
	}
	if ev == nil {
		return errors.New("event is nil")
	}
	selfValue := reflect.ValueOf(self)
	if selfValue.Kind() != reflect.Ptr || selfValue.IsNil() {
		return errors.New("entity must be a non-nil pointer")
	}
	callbackMethod := "Apply" + ev.GetName()
	callbackCall := selfValue.MethodByName(callbackMethod)
	if callbackCall.IsValid() {
		methodType := callbackCall.Type()
		eventType := reflect.TypeOf((*event.Event)(nil)).Elem()
		if methodType.NumIn() != 1 || methodType.NumOut() != 0 || !methodType.In(0).Implements(eventType) {
			return fmt.Errorf("apply method %s must have signature func(event.Event)", callbackMethod)
		}
		callbackCall.Call([]reflect.Value{reflect.ValueOf(ev)})
	}
	eb.Events = append(eb.Events, ev)
	return nil
}
