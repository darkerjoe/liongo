// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DDD 用例服务契约、注册表与输入模型
// +----------------------------------------------------------------------

package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

var serviceNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// Meta 请求元信息
type Meta struct {
	Lang    string
	UserID  string
	TraceID string
}

// Input 用例服务输入
type Input struct {
	Params map[string]any
	Args   []string
	Meta   Meta
}

// Page 分页结果; Items 由 Dispatcher 转成 data, 其余字段转成 meta
type Page struct {
	Items any
	Total int64
	Page  int
	Size  int
}

// Service 用例服务; 每个用例一个实现
type Service interface {
	Execute(ctx context.Context, in Input) (any, error)
}

// ServiceFactory 每请求创建一个 Service 实例
type ServiceFactory func() Service

// Registry 用例服务注册表, 并发安全
type Registry struct {
	mu       sync.RWMutex
	services map[string]ServiceFactory
}

// NewRegistry 创建注册表
func NewRegistry() *Registry {
	return &Registry{services: make(map[string]ServiceFactory)}
}

// Register 注册用例服务; context/usecase 不区分大小写
func (r *Registry) Register(contextName, usecase string, factory ServiceFactory) error {
	contextName = normalizeServiceName(contextName)
	usecase = normalizeServiceName(usecase)
	if contextName == "" || !serviceNamePattern.MatchString(contextName) {
		return fmt.Errorf("ddd: invalid service context %q", contextName)
	}
	if usecase == "" || !serviceNamePattern.MatchString(usecase) {
		return fmt.Errorf("ddd: invalid service usecase %q", usecase)
	}
	if factory == nil {
		return fmt.Errorf("ddd: nil factory for %s/%s", contextName, usecase)
	}
	key := serviceKey(contextName, usecase)

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.services[key]; exists {
		return fmt.Errorf("ddd: service %s already registered", key)
	}
	r.services[key] = factory
	return nil
}

// MustRegister 注册失败时 panic, 用于启动装配
func (r *Registry) MustRegister(contextName, usecase string, factory ServiceFactory) {
	if err := r.Register(contextName, usecase, factory); err != nil {
		panic(err)
	}
}

// Resolve 返回用例服务实例
func (r *Registry) Resolve(contextName, usecase string) (Service, bool) {
	contextName = normalizeServiceName(contextName)
	usecase = normalizeServiceName(usecase)
	if contextName == "" || usecase == "" {
		return nil, false
	}

	r.mu.RLock()
	factory, ok := r.services[serviceKey(contextName, usecase)]
	r.mu.RUnlock()
	if !ok || factory == nil {
		return nil, false
	}
	service := factory()
	if service == nil {
		return nil, false
	}
	return service, true
}

// Len 返回已注册用例数
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.services)
}

func serviceKey(contextName, usecase string) string {
	return contextName + "/" + usecase
}

func normalizeServiceName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
