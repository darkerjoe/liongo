// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/field/field.go
// +----------------------------------------------------------------------

package field

import (
	"context"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
)

// FromContext 读取字段级权限；缺失或拒绝时返回错误。
func FromContext(ctx context.Context) (core.FieldSet, error) {
	decision, ok := core.DecisionFrom(ctx)
	if !ok || !decision.Allow {
		return core.FieldSet{}, fmt.Errorf("%w: missing allow decision", core.ErrAuthorizationDenied)
	}
	return decision.Fields, nil
}

// ReadAllowed 判断字段是否可读；空白名单等于全部拒绝。
func ReadAllowed(fields core.FieldSet, name string) bool {
	return contains(fields.Read, name)
}

// WriteAllowed 判断字段是否可写；空白名单等于全部拒绝。
func WriteAllowed(fields core.FieldSet, name string) bool {
	return contains(fields.Write, name)
}

// FilterMap 只保留允许读取的 key；非 map 输入返回空 map。
func FilterMap(fields core.FieldSet, values map[string]any) map[string]any {
	result := make(map[string]any)
	for key, value := range values {
		if ReadAllowed(fields, key) {
			result[key] = value
		}
	}
	return result
}

// RequireWrite 校验待写字段全部在白名单内。
func RequireWrite(fields core.FieldSet, names []string) error {
	for _, name := range names {
		if !WriteAllowed(fields, name) {
			return fmt.Errorf("%w: field %s", core.ErrAuthorizationDenied, name)
		}
	}
	return nil
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == "*" || item == target {
			return true
		}
	}
	return false
}
