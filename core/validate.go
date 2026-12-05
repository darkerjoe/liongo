// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Validate 验证器接口
// +----------------------------------------------------------------------
package core

import "fmt"

// FieldErrors 字段错误集合: 字段名 -> 错误消息列表
type FieldErrors map[string][]string

// RuleFunc 自定义规则: value 为字段值, param 为规则参数
type RuleFunc func(value any, param string) bool

// Validate 验证器接口
type Validate interface {
	// Struct 按 validate tag 校验结构体(指针)
	Struct(v any) FieldErrors
	// Var 按规则串校验单值, 如 "required,min=1,max=64"
	Var(v any, rules string) FieldErrors
	// RegisterRule 注册自定义规则
	RegisterRule(name string, fn RuleFunc) Validate
	// SetMessages 覆盖默认错误消息(key: validate.required)
	SetMessages(messages map[string]string) Validate
}

// LocaleValidate 可选接口：按指定 locale 校验，不影响默认语言。
type LocaleValidate interface {
	Validate
	StructFor(locale string, v any) FieldErrors
	VarFor(locale string, v any, rules string) FieldErrors
}

// ValidateFactory 工厂函数类型
type ValidateFactory func(config map[string]any) (Validate, error)

// validateStore 组件注册存储
var validateStore = make(map[string]ValidateFactory)

// RegisterValidate 注册验证器组件
func RegisterValidate(name string, factory ValidateFactory) {
	if _, exists := validateStore[name]; exists {
		panic(fmt.Sprintf("the Validate component %s already registered", name))
	}
	validateStore[name] = factory
}

// NewValidate 选择验证器组件并实例化
func NewValidate(name string, config map[string]any) (Validate, error) {
	if fn, ok := validateStore[name]; ok {
		return fn(config)
	}
	return nil, fmt.Errorf("the Validate component %s not found", name)
}
