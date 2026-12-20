// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：route.go
// +----------------------------------------------------------------------

package liongo

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/v8/core"
)

// RegisterRoute 注册传输无关的 Route。
func (a *App) RegisterRoute(route core.Route) error {
	if a == nil || a.routes == nil {
		return errors.New("liongo: route registry is nil")
	}
	return a.routes.Register(route)
}

// MatchRoute 按 RouteRequest 匹配 Route。
func (a *App) MatchRoute(ctx context.Context, request core.RouteRequest) (core.RouteMatch, bool, error) {
	if a == nil || a.routes == nil {
		return core.RouteMatch{}, false, errors.New("liongo: route registry is nil")
	}
	return a.routes.Match(ctx, request)
}

// DispatchRoute 匹配 Route、执行 Guards，再分发到 Action。
func (a *App) DispatchRoute(ctx context.Context, request core.RouteRequest) (core.Reply, error) {
	match, ok, err := a.MatchRoute(ctx, request)
	if err != nil {
		return core.Reply{}, err
	}
	if !ok {
		if err != nil {
			return core.Reply{}, err
		}
		return core.Reply{}, core.ErrRouteNotFound
	}
	for _, guard := range match.Route.Guards() {
		if contextual, ok := guard.(core.ContextGuard); ok {
			next, err := contextual.CheckContext(ctx, request, match)
			if err != nil {
				return core.Reply{}, err
			}
			ctx = next
			continue
		}
		if err := guard.Check(ctx, request, match); err != nil {
			return core.Reply{}, err
		}
	}
	payload := request.Payload
	if payload == nil {
		payload = match.Params
	}
	return a.dispatchGeneric(ctx, core.Invocation{
		Entry:      request.Entry,
		Action:     match.Route.Action(),
		Resource:   request.Target,
		Payload:    payload,
		Metadata:   request.Metadata,
		Attributes: request.Attributes,
	})
}
