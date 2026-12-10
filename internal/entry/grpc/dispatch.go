package grpc

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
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
