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
package lang

import "github.com/darkerjoe/liongo/v8/core"

func init() {
	core.RegisterLang("texter", func(config map[string]any) (core.Lang, error) {
		return NewTexter(config)
	})
}
