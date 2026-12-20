// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 组件注册
// +----------------------------------------------------------------------
package cookie

import "github.com/darkerjoe/liongo/v8/core"

func init() {
	core.RegisterCookie("http", func(config map[string]any) (core.Cookie, error) {
		return NewHttp(config), nil
	})
}
