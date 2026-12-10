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

import "github.com/darkerjoe/liongo/apientry"

func init() {
	apientry.RegisterResponse("text", func(request apientry.Request, config map[string]any) (apientry.Response, error) {
		return NewText(request, config), nil
	})
}
