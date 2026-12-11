// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：core/entry.go
// +----------------------------------------------------------------------

package core

import (
	"context"
	"fmt"
)

// Entry 是入口驱动：HTTP、CLI、gRPC、MQ 等只负责运行方式与传输映射。
type Entry interface {
	Name() string
	Run(ctx context.Context, app Dispatcher) error
}

// EntryFactory 创建入口驱动；config 由应用装配层提供。
type EntryFactory func(config map[string]any) (Entry, error)

var entryStore = make(map[string]EntryFactory)

// RegisterEntry 注册入口驱动；重名 panic。
func RegisterEntry(name string, factory EntryFactory) {
	if name == "" {
		panic("the Entry component name cannot be empty")
	}
	if factory == nil {
		panic(fmt.Sprintf("the Entry component %s factory is nil", name))
	}
	if _, exists := entryStore[name]; exists {
		panic(fmt.Sprintf("the Entry component %s already registered", name))
	}
	entryStore[name] = factory
}

// NewEntry 按名称创建入口驱动。
func NewEntry(name string, config map[string]any) (Entry, error) {
	factory, ok := entryStore[name]
	if !ok {
		return nil, fmt.Errorf("the Entry component %s not found", name)
	}
	return factory(config)
}
