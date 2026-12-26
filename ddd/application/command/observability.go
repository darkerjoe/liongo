// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Command metrics and tracing middleware
// +----------------------------------------------------------------------
package command

import (
	"context"
	"time"

	"github.com/darkerjoe/liongo/core"
)

// MetricsMiddleware reports command counters and duration.
func MetricsMiddleware(metrics core.Metrics) Middleware {
	if metrics == nil {
		metrics = core.NoopMetrics{}
	}
	return func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, cmd Command) error {
			name := ""
			if cmd != nil {
				name = cmd.CommandName()
			}
			started := time.Now()
			err := next.Handle(ctx, cmd)
			tags := map[string]string{"command": name, "result": "ok"}
			if err != nil {
				tags["result"] = "error"
			}
			metrics.Counter("liongo_command_total", 1, tags)
			metrics.Histogram("liongo_command_duration_seconds", time.Since(started).Seconds(), tags)
			return err
		})
	}
}

// TraceMiddleware starts a tracer span around a command handler.
func TraceMiddleware(tracer core.Tracer) Middleware {
	if tracer == nil {
		tracer = core.NoopTracer{}
	}
	return func(next Handler) Handler {
		return HandlerFunc(func(ctx context.Context, cmd Command) error {
			name := "command"
			if cmd != nil && cmd.CommandName() != "" {
				name = "command:" + cmd.CommandName()
			}
			ctx, finish := tracer.Start(ctx, name)
			err := next.Handle(ctx, cmd)
			finish(err)
			return err
		})
	}
}
