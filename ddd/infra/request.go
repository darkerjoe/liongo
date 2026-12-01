// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Request DTO请求接口
// +----------------------------------------------------------------------
package infra

import (
	"encoding/json"
)

// Request DTO 子类接口
type RequestAbstract interface {
	ParseCallback() error
}
type Request interface {
	// 注册子类方法
	// RegisterAbstract(child RequestAbstract)
	// 解析用户传参到结构字段
	// ParseParames(parames map[string]any) error
	ParseParames(parames map[string]any, owner RequestAbstract) error
	// 返回 Cookie 参数对象
	// GetCookie() RequestCookie
	// 返回 Session 参数对象
	// GetSession() RequestSession
}

// RequestFactory 入参数据对象基础设施工厂类
type RequestFactory struct{}

// 架构函数
func NewRequestFactory() *RequestFactory {
	ins := &RequestFactory{}
	return ins
}

// 解析用户传参到结构字段
func (rf *RequestFactory) ParseParames(parames map[string]any, owner RequestAbstract) error {
	jsonBytes, err := json.Marshal(parames)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(jsonBytes, &owner); err != nil {
		return err
	}
	// 执行自有参数字段的回调方法
	return owner.ParseCallback()
}
