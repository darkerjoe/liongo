// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 路由扩展规则(Router 视图委托给 RouteTable)
// +----------------------------------------------------------------------
// 注意: 以下方法必须在 Builder() 之前调用, 构建完成后调用会 panic。
package router

// Id 设置 id 值
func (r *Router) Id(id string) *Router {
	r.table.Id(id)
	return r
}

// Ext 设置 ext 值
func (r *Router) Ext(ext []string) *Router {
	r.table.Ext(ext)
	return r
}

// DenyExt 设置 denyExt 值
func (r *Router) DenyExt(denyExt []string) *Router {
	r.table.DenyExt(denyExt)
	return r
}

// Domain 设置 domain 值
func (r *Router) Domain(domain []string) *Router {
	r.table.Domain(domain)
	return r
}

// Https HTTPS 检测
func (r *Router) Https() *Router {
	r.table.Https()
	return r
}

// Ajax Ajax 检测
func (r *Router) Ajax() *Router {
	r.table.Ajax()
	return r
}

// Pjax Pjax 检测
func (r *Router) Pjax() *Router {
	r.table.Pjax()
	return r
}

// Json JSON 检测
func (r *Router) Json() *Router {
	r.table.Json()
	return r
}

// CompleteMatch 是否完整匹配路由
func (r *Router) CompleteMatch() *Router {
	r.table.CompleteMatch()
	return r
}

// Header Header 检测
func (r *Router) Header(header map[string]string) *Router {
	r.table.Header(header)
	return r
}

// Version 路由版本检测
func (r *Router) Version(v string) *Router {
	r.table.Version(v)
	return r
}

// Regex 指定局部变量规则
func (r *Router) Regex(params map[string]string) *Router {
	r.table.Regex(params)
	return r
}

// Cache 请求缓存, 单位为秒
func (r *Router) Cache(s int64) *Router {
	r.table.Cache(s)
	return r
}

// Default 默认请求参数值
func (r *Router) Default(params map[string]string) *Router {
	r.table.Default(params)
	return r
}

// Append 追加额外的参数
func (r *Router) Append(params map[string]string) *Router {
	r.table.Append(params)
	return r
}

// Filter 请求变量过滤
func (r *Router) Filter(callback func(router *Router) map[string]string) *Router {
	r.table.patchRules(func(rule *Rule) { rule.filter = callback })
	return r
}

// Match 路由闭包检测
func (r *Router) Match(callback func(router *Router) bool) *Router {
	r.table.patchRules(func(rule *Rule) { rule.match = callback })
	return r
}
