// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/grpc/dispatch.go
// +----------------------------------------------------------------------

package grpc

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/v8/core"
)

// DispatchRoute projects a gRPC request and executes the matched Route.
func DispatchRoute(ctx context.Context, app core.Dispatcher, request Request) (core.Reply, error) {
	routeApp, ok := app.(core.RouteDispatcher)
	if !ok {
		return core.Reply{}, errors.New("entry grpc: route dispatcher is not available")
	}
	projected, err := (Requester{}).Project(ctx, request)
	if err != nil {
		return core.Reply{}, err
	}
	return routeApp.DispatchRoute(ctx, projected)
}
