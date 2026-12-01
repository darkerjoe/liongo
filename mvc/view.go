// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: framework view core
// +----------------------------------------------------------------------
package mvc

import "fmt"

type View interface{}

// ----- 注册组件
// ViewFactory 工厂函数类型：接收配置，返回组件实例
type ViewFactory func() (Model, error)

// viewStore 组件注册存储
var viewStore = make(map[string]ViewFactory)

// RegisterView 注册组件
func RegisterView(name string, factory ViewFactory) {
	viewStore[name] = factory
}

// NewView 选择组件并返回实例化对象
func NewView(name string) (View, error) {
	if fn, ok := viewStore[name]; ok {
		return fn()
	}
	return nil, fmt.Errorf("the View component %s not found", name)
}
