// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Stream 事件流接口
// +----------------------------------------------------------------------
package event

type Stream interface {
	// 取得事件流名称
	// @return string
	GetName() string
	// 取得事件流版本
	// @return string
	GetVersion() string
	// 设置事件流名称
	SetName(name string) Stream
	// 设置事件流版本
	SetVersion(version string) Stream
	// 重置事件流对象
	ReLoader(version string) Stream
}

// StreamBase 领域事件流父类
type StreamBase struct {
	Name    string // 领域事件流名称
	Version string // 领域事件流版本
}

// 架构函数
func StreamStatic(name, version string) *StreamBase {
	return &StreamBase{Name: name, Version: version}
}

// 取得事件流名称
func (esb *StreamBase) GetName() string {
	return esb.Name
}

// 取得事件流版本
func (esb *StreamBase) GetVersion() string {
	return esb.Version
}

// 设置事件流名称
func (esb *StreamBase) SetName(name string) Stream {
	esb.Name = name
	return esb
}

// 设置事件流版本
func (esb *StreamBase) SetVersion(version string) Stream {
	esb.Version = version
	return esb
}

// 重置事件流对象
func (esb *StreamBase) ReLoader(version string) Stream {
	name := esb.GetName()
	return StreamStatic(name, version)
}
