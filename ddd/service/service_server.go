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
package service

import (
	"encoding/json"
	"io"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/infra"
	"github.com/darkerjoe/liongo/ddd/model"
)

type Server interface {
	// 应用服务入口
	Handler(parames map[string]any) Server
	// 间调服务入口
	Execute(parames map[string]any) (entity model.Entity, err error)
	// 返回执行结果
	Render() map[string]any
	// 写出执行结果
	Writer(w io.Writer) error
}

// ServiceBase 领域服务父类
type ServiceBase struct {
	Db  core.Db
	Req infra.Request
	Res infra.Response
	Rep infra.Repository
}

// Initialize 初始化方法: 把选项真正装配到 sb
func (sb *ServiceBase) Initialize(opts ...ServiceFactoryOptions) {
	attr := DefaultServiceFactoryAttr()
	for _, opt := range opts {
		opt(attr)
	}
	sb.Db = attr.Db
	sb.Req = attr.Req
	sb.Res = attr.Res
	sb.Rep = attr.Rep
}

// Handle 应用服务模板: 调用业务函数并把结果写入响应
// fn 返回错误时通过 Res.Excepts 记录
func (sb *ServiceBase) Handle(parames map[string]any, fn func(params map[string]any) (model.Entity, error)) (model.Entity, error) {
	entity, err := fn(parames)
	if err != nil {
		if sb.Res != nil {
			sb.Res.Excepts([]error{err})
		}
		return nil, err
	}
	if entity != nil && sb.Res != nil {
		sb.Res.Data(entity.GetEntityAttr())
	}
	return entity, nil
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
		Req: infra.NewRequestFactory(),
		Res: infra.NewResponseFactory(),
	}

	// ins.Rep = factory.NewRepositoryFactory() // @todo: 26.07.16

	return ins
}

// 选项模式函数
type ServiceFactoryOptions func(*ServiceBase)

// WithReq 重置 Req
func WithReq(req infra.Request) ServiceFactoryOptions {
	return func(sb *ServiceBase) { sb.Req = req }
}

// WithRes 重置 Res
func WithRes(res infra.Response) ServiceFactoryOptions {
	return func(sb *ServiceBase) { sb.Res = res }
}

// WithRep 重置 Rep
func WithRep(rep infra.Repository) ServiceFactoryOptions {
	return func(sb *ServiceBase) { sb.Rep = rep }
}

// WithDb 注入数据库
func WithDb(db core.Db) ServiceFactoryOptions {
	return func(sb *ServiceBase) { sb.Db = db }
}
