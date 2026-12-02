// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: RouteTable 扩展规则(供门面包直接链式调用)
// +----------------------------------------------------------------------
// 注意: 以下方法必须在 Builder() 之前调用, 它们作用于"当前已注册的全部规则",
// 构建完成后调用会 panic。需要按规则区分时, 先注册一批规则再设置扩展。
package router

import "regexp"

// Id 设置 id 值
func (t *RouteTable) Id(id string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.id = id })
	return t
}

// Ext 设置 ext 值
func (t *RouteTable) Ext(ext []string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.ext = ext })
	return t
}

// DenyExt 设置 denyExt 值
func (t *RouteTable) DenyExt(denyExt []string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.denyExt = denyExt })
	return t
}

// Domain 设置 domain 值
func (t *RouteTable) Domain(domain []string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.domain = domain })
	return t
}

// Https HTTPS 检测
func (t *RouteTable) Https() *RouteTable {
	t.patchRules(func(rule *Rule) { rule.https = true })
	return t
}

// Ajax Ajax 检测
func (t *RouteTable) Ajax() *RouteTable {
	t.patchRules(func(rule *Rule) { rule.ajax = true })
	return t
}

// Pjax Pjax 检测
func (t *RouteTable) Pjax() *RouteTable {
	t.patchRules(func(rule *Rule) { rule.pjax = true })
	return t
}

// Json JSON 检测
func (t *RouteTable) Json() *RouteTable {
	t.patchRules(func(rule *Rule) { rule.json = true })
	return t
}

// CompleteMatch 是否完整匹配路由
func (t *RouteTable) CompleteMatch() *RouteTable {
	t.patchRules(func(rule *Rule) { rule.completeMatch = true })
	return t
}

// Header Header 检测
func (t *RouteTable) Header(header map[string]string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.header = header })
	return t
}

// Version 路由版本检测
func (t *RouteTable) Version(v string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.version = v })
	return t
}

// Regex 指定局部变量规则
func (t *RouteTable) Regex(params map[string]string) *RouteTable {
	temp := make(map[string]*regexp.Regexp, len(params))
	for key, val := range params {
		temp[key] = regexp.MustCompile(val)
	}
	t.patchRules(func(rule *Rule) { rule.regex = temp })
	return t
}

// Cache 请求缓存, 单位为秒
func (t *RouteTable) Cache(s int64) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.cache = s })
	return t
}

// Default 默认请求参数值
func (t *RouteTable) Default(params map[string]string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.def = params })
	return t
}

// Append 追加额外的参数
func (t *RouteTable) Append(params map[string]string) *RouteTable {
	t.patchRules(func(rule *Rule) { rule.append = params })
	return t
}
