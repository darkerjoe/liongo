// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: framework model core
// +----------------------------------------------------------------------
package mvc

import "fmt"

type Model interface{}

// ----- 注册组件
// ModelFactory 工厂函数类型：接收配置，返回组件实例
type ModelFactory func() (Model, error)

// modelStore 组件注册存储
var modelStore = make(map[string]ModelFactory)

// RegisterModel 注册组件
func RegisterModel(name string, factory ModelFactory) {
	modelStore[name] = factory
}

// NewController 选择组件并返回实例化对象
func NewModel(name string) (Model, error) {
	if fn, ok := modelStore[name]; ok {
		return fn()
	}
	return nil, fmt.Errorf("the Model component %s not found", name)
}
