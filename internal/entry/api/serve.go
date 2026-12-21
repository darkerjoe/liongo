// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/api/serve.go
// +----------------------------------------------------------------------

package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/darkerjoe/liongo/v8/core"
)

// ServeRoute executes the shared Route HTTP pipeline.
func ServeRoute(ctx context.Context, app core.RouteDispatcher, w http.ResponseWriter, r *http.Request, maxBodySize int64, requestName string, logger core.Logger) {
	ServeRouteWithFallback(ctx, app, w, r, maxBodySize, requestName, logger, nil)
}

// ServeRouteWithFallback executes Route/Action and invokes fallback only when
// the route itself is not found. Method-not-allowed remains a 405 response.
func ServeRouteWithFallback(ctx context.Context, app core.RouteDispatcher, w http.ResponseWriter, r *http.Request, maxBodySize int64, requestName string, logger core.Logger, fallback http.Handler) {
	if maxBodySize > 0 {
		if r.ContentLength > maxBodySize {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
		}
	}
	request, err := (Requester{}).Project(ctx, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if request.Attributes == nil {
		request.Attributes = make(map[string]any)
	}
	request.Attributes["api.request"] = r
	request.Attributes["api.response"] = w
	request.Attributes["api.request_name"] = requestName
	reply, err := app.DispatchRoute(ctx, request)
	if err != nil {
		if fallback != nil && errors.Is(err, core.ErrRouteNotFound) {
			fallback.ServeHTTP(w, r)
			return
		}
		if logger != nil {
			logger.Error("route dispatch failed", "error", err, "target", request.Target)
		}
		WriteError(w, err)
		return
	}
	if handled, _ := reply.Attr("api.handled"); handled == true {
		return
	}
	if err := (Responder{}).Respond(ctx, w, reply); err != nil {
		if logger != nil {
			logger.Error("route response failed", "error", err)
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
