// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 响应组件定义文件
// +----------------------------------------------------------------------
package apientry

import "fmt"

// Response 响应组件接口
type Response interface {
	// Header 设置标准响应头
	Header(key string) string
	// SetHeaders 设置响应头
	SetHeaders(key, val string) Response
	// Data 返回响应数据
	Data() any
	// SetData 设置响应数据
	SetData(data any) Response
	// Code 返回响应码
	Code() int
	// SetCode 设置响应码
	SetCode(statusCode int) Response
	// Page 返回分页数
	Page() int
	// SetPage 设置分页数
	SetPage(limit int) Response
	// 响应输出
	// 返回错误表示已经输出过, 或底层写入失败
	Send() error
}

// ----- 注册响应组件
// ResponseFactory 工厂函数类型：接收配置，返回组件实例
type ResponseFactory func(request Request, config map[string]any) (Response, error)

// responseStore 响应组件注册记录器
var responseStore = make(map[string]ResponseFactory)

// RegisterResponse 注册响应组件
func RegisterResponse(name string, factory ResponseFactory) {
	if _, exists := responseStore[name]; exists {
		panic(fmt.Sprintf("the Response component %s already registered", name))
	}
	responseStore[name] = factory
}

// NewResponse 选择响应组件并返回实例化对象
func NewResponse(name string, request Request, config map[string]any) (Response, error) {
	if fn, ok := responseStore[name]; ok {
		return fn(request, config)
	}
	return nil, fmt.Errorf("the Response component %s not found", name)
}
