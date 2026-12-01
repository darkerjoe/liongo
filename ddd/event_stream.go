// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: EventStream 事件流接口
// +----------------------------------------------------------------------
package ddd

type EventStream interface {
	// 取得事件流名称
	// @return string
	GetName() string
	// 取得事件流版本
	// @return string
	GetVersion() string
	// 设置事件流名称
	SetName(name string) EventStream
	// 设置事件流版本
	SetVersion(version string) EventStream
	// 重置事件流对象
	ReLoader(version string) EventStream
}

// EventStreamBase 领域事件流父类
type EventStreamBase struct {
	Name    string // 领域事件流名称
	Version string // 领域事件流版本
}

// 架构函数
func EventStreamStatic(name, version string) *EventStreamBase {
	return &EventStreamBase{Name: name, Version: version}
}

// 取得事件流名称
func (esb *EventStreamBase) GetName() string {
	return esb.Name
}

// 取得事件流版本
func (esb *EventStreamBase) GetVersion() string {
	return esb.Version
}

// 设置事件流名称
func (esb *EventStreamBase) SetName(name string) EventStream {
	esb.Name = name
	return esb
}

// 设置事件流版本
func (esb *EventStreamBase) SetVersion(version string) EventStream {
	esb.Version = version
	return esb
}

// 重置事件流对象
func (esb *EventStreamBase) ReLoader(version string) EventStream {
	name := esb.GetName()
	return EventStreamStatic(name, version)
}
