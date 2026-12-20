// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/grpc/requester.go
// +----------------------------------------------------------------------

package grpc

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/v8/core"
)

// Request is the transport-neutral gRPC request projection input.
type Request struct {
	Method     string
	Authority  string
	Payload    any
	Metadata   map[string][]string
	Attributes map[string]any
}

// Requester maps a gRPC call to RouteRequest.
type Requester struct{}

// Project implements core.Projector.
func (Requester) Project(_ context.Context, raw any) (core.RouteRequest, error) {
	request, ok := raw.(Request)
	if !ok {
		return core.RouteRequest{}, errors.New("grpc: Request is required")
	}
	return core.RouteRequest{
		Entry:      "grpc",
		Authority:  request.Authority,
		Protocol:   "grpc",
		Operation:  request.Method,
		Target:     request.Method,
		Payload:    request.Payload,
		Metadata:   request.Metadata,
		Params:     nil,
		Attributes: request.Attributes,
	}, nil
}
