// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 路由组件定义文件
// +----------------------------------------------------------------------
package apientry

import "fmt"

// RouteArgs 路由参数
type RouteArgs struct {
	Pattern string
	Addr    string
	Method  string
	Handler Handler
	// Options 可选的路由约束/扩展配置
	Options *RouteOptions
}

// Router 路由器接口
type Router interface {
	// Route 添加路由
	Route(rule RouteArgs) Router
	// Group 添加组别路由
	Group(name string, rules ...RouteArgs) Router
	// Builder 路由规则生成器
	Builder() error
	// Dispatch 路由匹配调度
	Dispatch() (Handler, map[string]string, bool)
}

// ----- 注册路由组件
// RouterFactory 工厂函数类型：接收配置，返回组件实例
type RouterFactory func(request Request) (Router, error)

// routerFactories 路由组件注册记录器
var routerFactories = make(map[string]RouterFactory)

// RegisterRouter 注册路由组件
func RegisterRouter(name string, factory RouterFactory) {
	if _, exists := routerFactories[name]; exists {
		panic(fmt.Sprintf("the Router component %s already registered", name))
	}
	routerFactories[name] = factory
}

// NewRouter 选择路由组件并返回实例化对象
func NewRouter(name string, request Request) (Router, error) {
	if fn, ok := routerFactories[name]; ok {
		return fn(request)
	}
	return nil, fmt.Errorf("the Router component %s not found", name)
}
