// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: rule 路由规则类型
// +----------------------------------------------------------------------
package router

import (
	"github.com/darkerjoe/liongo/apientry"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// 路由传参类型
type Rule struct {
	pattern string
	addr    string
	method  string
	handler apientry.Handler
	// ----- option 扩展规则
	id            string                    // 路由标识, 用于后续生成URL地址
	ext           []string                  // URL后缀检测，支持匹配多个后缀
	denyExt       []string                  // URL禁止后缀检测，支持匹配多个后缀
	domain        []string                  // 域名检测
	https         bool                      // 检测是否https请求
	ajax          bool                      // Ajax检测
	pjax          bool                      // Pjax检测
	json          bool                      // JSON检测
	completeMatch bool                      // 是否完整匹配路由 @todo: 废弃
	header        map[string]string         // Header检测
	version       string                    // 路由版本检测 @todo: 废弃
	regex         map[string]*regexp.Regexp // 指定局部变量规则
	def           map[string]string         // 路由可选变量的默认值
	append        map[string]string         // 追加额外的参数
	// 请求变量过滤
	filter func(router *Router) map[string]string
	// 路由闭包检测
	match func(router *Router) bool
	cache int64 // 请求缓存 @todo
}

// NewRule 规则传参函数
func NewRule(method, pattern string, handler apientry.Handler) *Rule {
	return &Rule{
		pattern: pattern,
		method:  strings.ToUpper(method),
		handler: handler,
	}
}

// applyOptions 应用路由扩展配置。
func (r *Rule) applyOptions(opts *apientry.RouteOptions) {
	if opts == nil {
		return
	}
	r.id = opts.ID
	r.ext = opts.Ext
	r.denyExt = opts.DenyExt
	r.domain = opts.Domain
	r.https = opts.HTTPS
	r.ajax = opts.Ajax
	r.pjax = opts.Pjax
	r.json = opts.JSON
	r.header = opts.Header
	r.def = opts.Default
	r.append = opts.Append
	r.cache = opts.Cache
	if len(opts.Regex) > 0 {
		r.regex = make(map[string]*regexp.Regexp, len(opts.Regex))
		for key, pattern := range opts.Regex {
			r.regex[key] = regexp.MustCompile(pattern)
		}
	}
}

// validator 验证器方法
func (r *Rule) validator(router *Router) bool {
	request := router.request

	if len(r.ext) != 0 {
		if !slices.Contains(r.ext, request.UrlSuffix()) {
			return false
		}
	}
	if len(r.denyExt) != 0 {
		if slices.Contains(r.denyExt, request.UrlSuffix()) {
			return false
		}
	}
	if len(r.domain) != 0 {
		if !slices.Contains(r.domain, request.Host(false)) {
			return false
		}
	}
	if r.https {
		if request.Scheme() != "https" {
			return false
		}
	}
	if r.ajax {
		if !request.IsAjax() {
			return false
		}
	}
	if r.pjax {
		if !request.IsPjax() {
			return false
		}
	}
	if r.json {
		if !request.IsJson() {
			return false
		}
	}
	if r.header != nil {
		for key, val := range r.header {
			// @todo: 是否使用 strings.Contains 进行宽松判断?
			if request.HR().Header.Get(key) != val {
				return false
			}
		}
	}
	if r.regex != nil {
		for key, regex := range r.regex {
			if val, ok := router.matchParams[key]; ok {
				if !regex.MatchString(val) {
					return false
				}
			}
		}
	}
	// 默认值: 只补请求中不存在的参数, 且不得修改规则自身(规则构建后只读)
	if len(r.def) != 0 {
		for key, val := range r.def {
			if _, exists := router.matchParams[key]; !exists {
				router.matchParams[key] = val
			}
		}
	}
	if r.append != nil {
		maps.Copy(router.matchParams, r.append)
	}
	if r.filter != nil {
		params := r.filter(router)
		if params != nil {
			maps.Copy(router.matchParams, params)
		}
	}
	if r.match != nil {
		if ok := r.match(router); !ok {
			return false
		}
	}
	if r.cache > 0 && r.cacheable() {
		cacheKey := router.buildCacheKey()
		router.table.routeCache().Set(cacheKey, r.cache, router)
	}
	return true
}

// cacheable 判断规则是否允许缓存结果
// 带域名/Header/后缀/正则/闭包等请求相关约束的规则不缓存, 避免缓存命中绕过校验
func (r *Rule) cacheable() bool {
	return len(r.domain) == 0 &&
		len(r.header) == 0 &&
		len(r.ext) == 0 &&
		len(r.denyExt) == 0 &&
		len(r.regex) == 0 &&
		!r.https && !r.ajax && !r.json &&
		r.version == "" &&
		r.match == nil && r.filter == nil
}
