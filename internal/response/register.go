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

import "github.com/darkerjoe/liongo/v8/internal/entry/api"

func init() {
	api.RegisterResponse("text", func(request api.Request, config map[string]any) (api.Response, error) {
		return NewText(request, config), nil
	})
}
