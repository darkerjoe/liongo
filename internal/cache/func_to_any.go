// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: toAny 使用泛型断言值类型
// +----------------------------------------------------------------------
package cache

import (
	"fmt"
	"strconv"
)

var (
	TypeConvertError = fmt.Errorf("type convert error")
)

// toInt 将常见数值类型或数字字符串安全转换为 int
// 转换失败时返回 (0,false), 不做 panic
func toInt(a any) (int, bool) {
	switch v := a.(type) {
	case int:
		return v, true
	case int8:
		return int(v), true
	case int16:
		return int(v), true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint:
		return int(v), true
	case uint8:
		return int(v), true
	case uint16:
		return int(v), true
	case uint32:
		return int(v), true
	case uint64:
		return int(v), true
	case float32:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

// 使用泛型断言值类型
func toAny[T any](a any) (T, error) {
	var t T
	switch any(t).(type) {
	case bool:
		v, err := strconv.ParseBool(a.(string))
		if err != nil {
			return t, err
		}
		t = any(v).(T)
	case string:
		v, ok := a.(T)
		if !ok {
			return t, TypeConvertError
		}
		t = v
	// case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
	case int, int8, int16, int32, int64:
		v, ok := a.(T)
		if !ok {
			return t, TypeConvertError
		}
		t = v
	}
	return t, nil
}
