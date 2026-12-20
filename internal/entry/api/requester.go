// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package api contains the HTTP/API entry and route requester.
// +----------------------------------------------------------------------

// Package api contains the HTTP/API entry and route requester.
package api

import (
	"context"
	"errors"
	"net/http"
	"path"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// Requester maps an HTTP request to RouteRequest.
type Requester struct{}

// Project implements core.Projector.
func (Requester) Project(_ context.Context, raw any) (core.RouteRequest, error) {
	request, ok := raw.(*http.Request)
	if !ok || request == nil {
		return core.RouteRequest{}, errors.New("api: *http.Request is required")
	}
	protocol := request.URL.Scheme
	if protocol == "" {
		protocol = "http"
		if request.TLS != nil {
			protocol = "https"
		}
	}
	format := strings.TrimPrefix(path.Ext(request.URL.Path), ".")
	params := make(map[string]string)
	for key, values := range request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}
	return core.RouteRequest{
		Entry:     "api",
		Authority: request.Host,
		Protocol:  protocol,
		Operation: request.Method,
		Target:    request.URL.Path,
		Format:    format,
		Metadata:  map[string][]string(request.Header.Clone()),
		Params:    params,
		Attributes: map[string]any{
			"api.ajax": request.Header.Get("X-Requested-With") == "XMLHttpRequest",
			"api.pjax": request.Header.Get("X-PJAX") == "true",
			"api.json": strings.Contains(request.Header.Get("Accept"), "application/json"),
		},
	}, nil
}
