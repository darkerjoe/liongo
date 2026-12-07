// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: api 请求组件Api模式类
// +----------------------------------------------------------------------
package request

import "net/http"

type api struct {
	base
}

// 架构函数
func NewApi(w http.ResponseWriter, r *http.Request) *api {
	// 限制请求体大小, 防止一次性读入超大 body
	if limit := maxBodySize(r); limit > 0 && r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}
	ins := &api{}
	// 初始化父级嵌入
	ins.initialize(r, w)
	// 初始化 Cookie
	ins.InitCookies()
	return ins
}

// InitCookies 加载Cookies到map: 后续交由Cookie组件处理
func (a *api) InitCookies() {
	for _, cookie := range a.hr.Cookies() {
		a.cookie = append(a.cookie, *cookie)
	}
}
