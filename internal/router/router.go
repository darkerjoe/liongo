// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Router 路由器(每请求视图)
// +----------------------------------------------------------------------
package router

import (
	"github.com/darkerjoe/liongo/apientry"
	"regexp"
	"strings"
)

// Router 路由器的每请求视图
// 路由规则与树由进程级 RouteTable 持有, 本结构只保存本次请求的匹配状态
type Router struct {
	table        *RouteTable
	request      apientry.Request
	matchHandler apientry.Handler
	matchParams  map[string]string
	matchPattern string
}

// MatchedPattern 返回本次命中路由的模板；未命中返回空串。
func (r *Router) MatchedPattern() string { return r.matchPattern }

// 三段前缀正则: 进程级编译一次
var prefixRegex = func() *regexp.Regexp {
	expr, _ := BuildPrefixRegexp("/<entry>/<controller>/<action>")
	return regexp.MustCompile(expr)
}()

// NewRouterWithTable 绑定进程级路由表创建路由器
func NewRouterWithTable(table *RouteTable, request apientry.Request) *Router {
	if table == nil {
		table = NewRouteTable()
	}
	return &Router{
		table:   table,
		request: request,
	}
}

// 路由器架构函数: 自带独立路由表(适合单测与一次性使用)
func NewRouter(request apientry.Request) *Router {
	return NewRouterWithTable(NewRouteTable(), request)
}

// Route 添加路由
func (r *Router) Route(rule apientry.RouteArgs) apientry.Router {
	r.table.Route(rule)
	return r
}

// Group 添加组别路由
func (r *Router) Group(name string, rules ...apientry.RouteArgs) apientry.Router {
	r.table.Group(name, rules...)
	return r
}

// Builder 路由规则生成器
func (r *Router) Builder() error {
	return r.table.Builder()
}

// Dispatch 路由匹配调度
func (r *Router) Dispatch() (apientry.Handler, map[string]string, bool) {
	if cache, ok := r.table.routeCache().Get(r.buildCacheKey()); ok {
		params := cloneParams(cache.params)
		r.matchHandler = cache.handler
		r.matchParams = params
		r.matchPattern = cache.pattern
		r.request.SetParams(params)
		return cache.handler, params, true
	}
	// 处理 Path 模块前缀
	lawPath := buildLawPath(r.request.Path())
	// 根据规则取出前缀结束位置(正则已进程级编译, 用 Index 避免子匹配分配)
	prefixLoc := prefixRegex.FindStringIndex(lawPath)
	if prefixLoc == nil {
		return nil, nil, false
	}
	// 取出参数路径
	paramPath := lawPath[prefixLoc[1]:]
	// 方法名一律大写
	method := strings.ToUpper(r.request.Method())
	// 去除前后斜杠并分割
	path := strings.Trim(paramPath, "/")
	var segments []string
	if path == "" {
		segments = []string{}
	} else {
		segments = strings.Split(path, "/")
	}
	params := make(map[string]string) // 每次新建，避免污染
	matched, matchHandler, matchRule, params := recursionMatch(method, segments, r.table.rootNode(), 0, params)

	if matched && matchHandler != nil {
		r.matchParams = params
		r.matchHandler = matchHandler
		r.matchPattern = matchRule.pattern
		// 检查路由扩展规则
		if matchRule.validator(r) {
			// 路由参数回填到 Request, 供 handler 直接读取
			r.request.SetParams(params)
			return matchHandler, params, matched
		}
	}
	return nil, nil, false
}

// buildCacheKey 生成缓存标识
// Host 参与 key: 多域名场景下同一路径可能对应不同 handler
func (r *Router) buildCacheKey() string {
	return r.request.Method() + "=" + r.request.Host(false) + "=" + r.request.Path()
}

// cloneParams 复制路由参数, 避免缓存中的 map 被 handler 修改
func cloneParams(params map[string]string) map[string]string {
	cloned := make(map[string]string, len(params))
	for key, val := range params {
		cloned[key] = val
	}
	return cloned
}
