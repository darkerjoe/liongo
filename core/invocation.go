// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：core/invocation.go
// +----------------------------------------------------------------------

package core

import (
	"fmt"
	"strconv"
)

// Invocation 是传输无关的调用意图。
// 入口专属字段放入 Attributes，核心字段保持强类型。
type Invocation struct {
	Entry      string
	Action     string
	Resource   string
	Payload    any
	Metadata   map[string][]string
	Attributes map[string]any
}

// Reply 是传输无关的调用结果。
type Reply struct {
	Code       string
	Data       any
	Metadata   map[string][]string
	Attributes map[string]any
	Error      error
}

// Attr 返回 Attributes 中的值。
func (i Invocation) Attr(key string) (any, bool) {
	value, ok := i.Attributes[key]
	return value, ok
}

// StringAttr 返回 Attributes 中的字符串值。
func (i Invocation) StringAttr(key string) string {
	value, ok := i.Attributes[key]
	if !ok {
		return ""
	}
	return fmt.Sprint(value)
}

// IntAttr 返回 Attributes 中的整数值。
func (i Invocation) IntAttr(key string) int {
	value, ok := i.Attributes[key]
	if !ok {
		return 0
	}
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, _ := strconv.Atoi(typed)
		return parsed
	default:
		return 0
	}
}

// Attr 返回 Reply Attributes 中的值。
func (r Reply) Attr(key string) (any, bool) {
	value, ok := r.Attributes[key]
	return value, ok
}

// IntAttr 返回 Reply Attributes 中的整数值。
func (r Reply) IntAttr(key string) int {
	value, ok := r.Attributes[key]
	if !ok {
		return 0
	}
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, _ := strconv.Atoi(typed)
		return parsed
	default:
		return 0
	}
}
