// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 注册文件
// +----------------------------------------------------------------------
package cache

import "github.com/darkerjoe/liongo/v8/core"

func init() {
	core.RegisterCache("smap", func(config map[string]any) (core.Cache, error) {
		return NewSmap(config), nil
	})
}
