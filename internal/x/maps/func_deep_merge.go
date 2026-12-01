// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DeepMerge map深度合并函数
// +----------------------------------------------------------------------
package maps

import "github.com/adutra/goalesce"

func DeepMerge[T map[string]any](old, new T) (T, error) {
	result, err := goalesce.DeepMerge(old, new)
	if err != nil {
		return nil, err
	}
	return result, err
}
