package core

import "context"

// Dispatcher 统一分发 Invocation；入口驱动不直接依赖 HTTP 路由。
type Dispatcher interface {
	Dispatch(ctx context.Context, invocation Invocation) (Reply, error)
}

// DispatchHandler 是传输无关的业务处理器。
type DispatchHandler func(ctx context.Context, invocation Invocation) (Reply, error)
