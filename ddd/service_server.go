// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Server 服务器服务接口
// +----------------------------------------------------------------------
package ddd

import (
	"encoding/json"
	"io"

	"github.com/darkerjoe/liongo/core"
)

type Server interface {
	// 应用服务入口
	Handler(parames map[string]any) Server
	// 间调服务入口
	Execute(parames map[string]any) (entity Entity, err error)
	// 返回执行结果
	Render() map[string]any
	// 写出执行结果
	Writer(w io.Writer) error
}

// ServiceBase 领域服务父类
type ServiceBase struct {
	db  core.Db
	Req Request
	Res Response
	Rep Repository
}

// Initialize 初始化方法
func (sb *ServiceBase) Initialize(opts ...ServiceFactoryOptions) {
	attr := DefaultServiceFactoryAttr()
	for _, opt := range opts {
		opt(attr)
	}
}

// Render 返回执行结果
func (sb *ServiceBase) Render() map[string]any {
	return sb.Res.Render()
}

// Writer 写出执行结果
func (sb *ServiceBase) Writer(w io.Writer) error {
	enc := json.NewEncoder(w)
	return enc.Encode(sb.Res.Render())
}

// 默认属性
func DefaultServiceFactoryAttr() *ServiceBase {
	ins := &ServiceBase{
		Req: NewRequestFactory(),
		Res: NewResponseFactory(),
	}

	// ins.Rep = factory.NewRepositoryFactory() // @todo: 26.07.16

	return ins
}

// 选项模式函数
type ServiceFactoryOptions func(*ServiceBase)

// WithReq 重置 Req
func WithReq(req Request) ServiceFactoryOptions {
	return func(sb *ServiceBase) { sb.Req = req }
}

// WithRes 重置 Res
func WithRes(res Response) ServiceFactoryOptions {
	return func(sb *ServiceBase) { sb.Res = res }
}

// WithRep 重置 Rep
func WithRep(rep Repository) ServiceFactoryOptions {
	return func(sb *ServiceBase) { sb.Rep = rep }
}
