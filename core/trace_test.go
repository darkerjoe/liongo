// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：trace_test.go
// +----------------------------------------------------------------------

package core

import (
	"net/http"
	"testing"
)

func TestTraceIDFromHeader(t *testing.T) {
	header := http.Header{}
	header.Set("X-Trace-Id", "trace-1")
	if got := TraceIDFromHeader(header); got != "trace-1" {
		t.Fatalf("TraceIDFromHeader() = %q", got)
	}
	if got := TraceIDFromHeader(nil); got != "" {
		t.Fatalf("TraceIDFromHeader(nil) = %q", got)
	}
}

func TestTraceIDFromHTTP(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", "req-1")
	if got := TraceIDFromHTTP(req); got != "req-1" {
		t.Fatalf("TraceIDFromHTTP() = %q", got)
	}
	if got := TraceIDFromHTTP(nil); got != "" {
		t.Fatalf("TraceIDFromHTTP(nil) = %q", got)
	}
}
