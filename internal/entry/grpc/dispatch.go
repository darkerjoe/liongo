package grpc

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
)

// RouteDispatcher is implemented by an application that supports Route dispatch.
type RouteDispatcher interface {
	DispatchRoute(ctx context.Context, request core.RouteRequest) (core.Reply, error)
}

// Dispatch projects a gRPC request and executes the matched Route.
func Dispatch(ctx context.Context, app core.Dispatcher, request Request) (core.Reply, error) {
	routeApp, ok := app.(RouteDispatcher)
	if !ok {
		return core.Reply{}, errors.New("entry grpc: route dispatcher is not available")
	}
	projected, err := (Requester{}).Project(ctx, request)
	if err != nil {
		return core.Reply{}, err
	}
	return routeApp.DispatchRoute(ctx, projected)
}
