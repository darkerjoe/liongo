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
package response

import "github.com/darkerjoe/liongo/core"

func init() {
	core.RegisterResponse("text", func(request core.Request, config map[string]any) (core.Response, error) {
		return NewText(request, config), nil
	})
}
