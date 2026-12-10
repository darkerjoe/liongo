// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 请求链路 ID 提取
// +----------------------------------------------------------------------
package core

import (
	"github.com/darkerjoe/liongo/apientry"
	"net/http"
	"strings"
)

var traceHeaders = []string{"X-Request-Id", "X-Trace-Id", "X-Trace-ID"}

// TraceIDFromHeader 从 HTTP Header 提取链路 ID。
func TraceIDFromHeader(header map[string][]string) string {
	for _, key := range traceHeaders {
		for name, values := range header {
			if !strings.EqualFold(name, key) || len(values) == 0 {
				continue
			}
			return values[0]
		}
	}
	return ""
}

// TraceIDFromHTTP 从 *http.Request 提取链路 ID。
func TraceIDFromHTTP(r *http.Request) string {
	if r == nil {
		return ""
	}
	return TraceIDFromHeader(r.Header)
}

// TraceID 从 apientry.Request 提取链路 ID。
func TraceID(req apientry.Request) string {
	if req == nil {
		return ""
	}
	return TraceIDFromHeader(req.Header())
}
