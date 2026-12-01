// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: framework controller core
// +----------------------------------------------------------------------
package mvc

import (
	"fmt"

	"github.com/darkerjoe/liongo/core"
)

type Controller interface{}

// ----- 注册组件
// ControllerFactory 工厂函数类型：接收配置，返回组件实例
type ControllerFactory func(request core.Request, response core.Response) (Controller, error)

// controllerStore 组件注册存储
var controllerStore = make(map[string]ControllerFactory)

// RegisterController 注册组件
func RegisterController(name string, factory ControllerFactory) {
	controllerStore[name] = factory
}

// NewController 选择组件并返回实例化对象
func NewController(name string, request core.Request, response core.Response) (Controller, error) {
	if fn, ok := controllerStore[name]; ok {
		return fn(request, response)
	}
	return nil, fmt.Errorf("the Controller component %s not found", name)
}
