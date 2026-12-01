// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Cookie cookie接口
// +----------------------------------------------------------------------
package core

import (
	"fmt"
	"net/http"
)

type Cookie interface {
	// 返回指定 cookie 的值
	Get(name string) *http.Cookie
	// 设置Cookie
	Set(cookie *http.Cookie)
	// 检查是否存在 cookie
	Has(name string) bool
	// 删除Cookie
	Del(name string) bool
	// 最终写入 cookie 到 http.ResponseWriter
	Save(w http.ResponseWriter)
}

// ----- 注册Cookie组件
// CookieFactory 工厂函数类型：接收配置，返回组件实例
type CookieFactory func(config map[string]any) (Cookie, error)

// cookieStore 日志组件注册存储
var cookieStore = make(map[string]CookieFactory)

// RegisterCookie 注册日志组件
func RegisterCookie(name string, factory CookieFactory) {
	if _, exists := cookieStore[name]; exists {
		panic(fmt.Sprintf("the Cookie component %s already registered", name))
	}
	cookieStore[name] = factory
}

// NewCookie 选择请求组件并返回实例化对象
func NewCookie(name string, config map[string]any) (Cookie, error) {
	if fn, ok := cookieStore[name]; ok {
		return fn(config)
	}
	return nil, fmt.Errorf("the Cookie component %s not found", name)
}
