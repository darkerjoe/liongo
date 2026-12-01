// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Map2Struct map转结构体
// +----------------------------------------------------------------------
package maps

import (
	"encoding/json"
	"errors"
	"reflect"
)

// ErrInvalidTarget 目标参数必须是非 nil 指针
var ErrInvalidTarget = errors.New("maps: target must be a non-nil pointer")

// Map2Struct 将 map（或任意可 JSON 序列化的值）填充到目标结构体指针
// v 必须是非 nil 指针, 否则返回 ErrInvalidTarget
func Map2Struct(m any, v any) error {
	if v == nil {
		return ErrInvalidTarget
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return ErrInvalidTarget
	}
	jsonBytes, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonBytes, v)
}
