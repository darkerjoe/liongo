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
package request

import (
	"net/http"

	"github.com/darkerjoe/liongo/core"
)

func init() {
	// 注册 API 请求处理类型
	core.RegisterRequest("api", func(r *http.Request, w http.ResponseWriter) (core.Request, error) {
		return NewApi(w, r), nil
	})
	// 注册 CLI 请求处理类型
	core.RegisterRequest("cli", func(r *http.Request, w http.ResponseWriter) (core.Request, error) {
		return NewCli(), nil
	})
}
