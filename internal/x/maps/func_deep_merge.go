// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DeepMerge map 深度合并（零第三方依赖）
// +----------------------------------------------------------------------
package maps

import "reflect"

// DeepMerge 深度合并 old 与 new，返回新 map，不修改入参。
//
// 规则：
//   - 两边都是 map[string]any：递归合并；
//   - new 中值为 nil：视为未提供，保留 old 的值；
//   - 其余情况：new 覆盖 old（包括 false/0/"" 等零值）；
//   - 返回值中的 map[string]any、[]any、[]string 为副本，避免与入参共享引用。
//
// 注意：
//   - 不支持循环引用（配置 map 不应有环）；
//   - 非 map[string]any 的 map、以及 []any/[]string 之外的切片按原子值处理
//     （切片做浅拷贝，map 不保证深拷贝）。
func DeepMerge[T ~map[string]any](old, new T) (T, error) {
	merged := mergeMaps(map[string]any(old), map[string]any(new))
	return T(merged), nil
}

func mergeMaps(base, override map[string]any) map[string]any {
	if base == nil && override == nil {
		return nil
	}

	merged := make(map[string]any, len(base)+len(override))
	for key, value := range base {
		merged[key] = cloneValue(value)
	}
	for key, value := range override {
		if value == nil {
			continue // nil 表示“未提供”，不覆盖已有值
		}
		if old, exists := merged[key]; exists {
			merged[key] = mergeValue(old, value)
			continue
		}
		merged[key] = cloneValue(value)
	}
	return merged
}

func mergeValue(base, override any) any {
	baseMap, baseOK := base.(map[string]any)
	overrideMap, overrideOK := override.(map[string]any)
	if baseOK && overrideOK {
		return mergeMaps(baseMap, overrideMap)
	}
	return cloneValue(override)
}

func cloneValue(value any) any {
	switch typed := value.(type) {
	case nil:
		return nil
	case map[string]any:
		if typed == nil {
			return map[string]any(nil)
		}
		copied := make(map[string]any, len(typed))
		for key, item := range typed {
			copied[key] = cloneValue(item)
		}
		return copied
	case []any:
		if typed == nil {
			return []any(nil)
		}
		copied := make([]any, len(typed))
		for i, item := range typed {
			copied[i] = cloneValue(item)
		}
		return copied
	case []string:
		if typed == nil {
			return []string(nil)
		}
		return append([]string(nil), typed...)
	default:
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Slice {
			if rv.IsNil() {
				return value
			}
			copied := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Len())
			reflect.Copy(copied, rv)
			return copied.Interface()
		}
		return value
	}
}
