// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: RouteTable 进程级路由表
// +----------------------------------------------------------------------
package router

import (
	"fmt"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"strings"
	"sync"
)

// RouteTable 进程级路由表
// 启动时注册规则并调用 Builder() 构建一次, 之后只读;
// 每条请求用 NewRouterWithTable 生成轻量视图, 无需重建路由树
type RouteTable struct {
	mu       sync.RWMutex
	root     *node
	rules    []*Rule
	handlers map[string]api.Handler
	built    bool
	cache    *cache
}

// NewRouteTable 架构函数
func NewRouteTable() *RouteTable {
	return &RouteTable{
		root:     &node{handlers: make(map[string]api.Handler)},
		handlers: make(map[string]api.Handler),
		cache:    NewCache(),
	}
}

// RegisterHandler 注册命名 handler，供 routes.json / AddRoute 使用。
func (t *RouteTable) RegisterHandler(name string, handler api.Handler) *RouteTable {
	if strings.TrimSpace(name) == "" {
		panic("router: handler name cannot be empty")
	}
	if handler == nil {
		panic("router: handler cannot be nil")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, exists := t.handlers[name]; exists {
		panic("router: handler already registered: " + name)
	}
	t.handlers[name] = handler
	return t
}

// LookupHandler 查找命名 handler。
func (t *RouteTable) LookupHandler(name string) (api.Handler, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	handler, ok := t.handlers[name]
	return handler, ok
}

// Route 添加路由
func (t *RouteTable) Route(rule api.RouteArgs) *RouteTable {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.addRuleLocked(rule.Pattern, rule.Method, rule.Handler, rule.Options)
	return t
}

// AddRoute 添加带扩展配置的路由。
func (t *RouteTable) AddRoute(pattern, method string, handler api.Handler, opts *api.RouteOptions) *RouteTable {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.addRuleLocked(pattern, method, handler, opts)
	return t
}

func (t *RouteTable) addRuleLocked(pattern, method string, handler api.Handler, opts *api.RouteOptions) {
	if t.built {
		panic("router: cannot add route after Builder()")
	}
	rule := NewRule(method, pattern, handler)
	rule.applyOptions(opts)
	t.rules = append(t.rules, rule)
}

// Group 添加组别路由
func (t *RouteTable) Group(name string, rules ...api.RouteArgs) *RouteTable {
	name = "/" + strings.Trim(name, "/") + "/"
	for _, rule := range rules {
		t.Route(api.RouteArgs{
			Pattern: name + strings.Trim(rule.Pattern, "/"),
			Method:  rule.Method,
			Handler: rule.Handler,
			Options: rule.Options,
		})
	}
	return t
}

// Builder 构建路由树, 幂等; 无规则时返回错误
func (t *RouteTable) Builder() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.built {
		return nil
	}
	if len(t.rules) == 0 {
		return fmt.Errorf("there are no router rules that can be generated")
	}
	for _, rule := range t.rules {
		t.processAddition(*rule)
	}
	// 变量回溯归位
	t.rules = nil
	t.built = true
	return nil
}

// IsBuilt 返回是否已完成构建
func (t *RouteTable) IsBuilt() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.built
}

// BuildEmpty marks an empty table as built for Route-only applications.
func (t *RouteTable) BuildEmpty() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rules = nil
	t.built = true
}

// processAddition 处理新增: 为所有候选终点注册 handler
func (t *RouteTable) processAddition(rule Rule) {
	segments := strings.Split(strings.Trim(rule.pattern, "/"), "/")
	if len(segments) == 1 && segments[0] == "" {
		segments = []string{} // 根路径
	}
	endpoints := buildEndPoints(t.root, segments)
	for _, ep := range endpoints {
		ep.handlers[rule.method] = rule.handler
		ep.rule = rule
	}
}

// patchRules 对本次已注册的规则批量打补丁
// 必须在 Builder() 之前调用; 构建后调用会 panic
func (t *RouteTable) patchRules(fn func(rule *Rule)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.built {
		panic("router: cannot modify rule after Builder()")
	}
	for _, rule := range t.rules {
		fn(rule)
	}
}

// rootNode 返回根节点(构建完成后树不可变, 只读取指针)
func (t *RouteTable) rootNode() *node {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.root
}

// routeCache 返回路由缓存
func (t *RouteTable) routeCache() *cache {
	return t.cache
}
