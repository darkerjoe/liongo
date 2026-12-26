// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Query metrics and tracing middleware
// +----------------------------------------------------------------------
package query

import (
	"context"
	"time"

	"github.com/darkerjoe/liongo/core"
)

// MetricsMiddleware reports query counters and duration.
func MetricsMiddleware(metrics core.Metrics) Middleware {
	if metrics == nil {
		metrics = core.NoopMetrics{}
	}
	return func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, q Query) (any, error) {
			name := ""
			if q != nil {
				name = q.QueryName()
			}
			started := time.Now()
			result, err := next.Handle(ctx, q)
			tags := map[string]string{"query": name, "result": "ok"}
			if err != nil {
				tags["result"] = "error"
			}
			metrics.Counter("liongo_query_total", 1, tags)
			metrics.Histogram("liongo_query_duration_seconds", time.Since(started).Seconds(), tags)
			return result, err
		})
	}
}

// TraceMiddleware starts a tracer span around a query handler.
func TraceMiddleware(tracer core.Tracer) Middleware {
	if tracer == nil {
		tracer = core.NoopTracer{}
	}
	return func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, q Query) (any, error) {
			name := "query"
			if q != nil && q.QueryName() != "" {
				name = "query:" + q.QueryName()
			}
			ctx, finish := tracer.Start(ctx, name)
			result, err := next.Handle(ctx, q)
			finish(err)
			return result, err
		})
	}
}
