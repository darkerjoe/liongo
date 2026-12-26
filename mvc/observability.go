// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC action observability and request context propagation
// +----------------------------------------------------------------------
package mvc

import (
	"context"
	"errors"
	"time"

	"github.com/darkerjoe/liongo/internal/entry/api"
)

type requestWithContext struct {
	api.Request
	ctx context.Context
}

func (r requestWithContext) Ctx() context.Context { return r.ctx }

func (d *Dispatcher) observe(controllerName, actionName string, next ActionFunc) ActionFunc {
	if d.metrics == nil && d.tracer == nil && d.logger == nil {
		return next
	}
	return func(ctx *Context) (any, error) {
		started := time.Now()
		var finish func(error)
		if d.tracer != nil {
			spanCtx, tracerFinish := d.tracer.Start(ctx.Request.Ctx(), "mvc:"+controllerName+"/"+actionName)
			ctx.Request = requestWithContext{Request: ctx.Request, ctx: spanCtx}
			finish = tracerFinish
		}
		result, err := next(ctx)
		if finish != nil {
			finish(err)
		}
		resultLabel := "ok"
		if errors.Is(err, ErrHandled) {
			resultLabel = "handled"
		} else if err != nil {
			resultLabel = "error"
		}
		if d.metrics != nil {
			tags := map[string]string{
				"controller": controllerName, "action": actionName,
				"method": ctx.Request.Method(), "result": resultLabel,
			}
			d.metrics.Counter("liongo_mvc_actions_total", 1, tags)
			d.metrics.Histogram("liongo_mvc_action_duration_seconds", time.Since(started).Seconds(), tags)
		}
		if d.logger != nil {
			if err != nil && !errors.Is(err, ErrHandled) {
				d.logger.Error("mvc: action failed", "controller", controllerName, "action", actionName, "err", err.Error())
			} else {
				d.logger.Debug("mvc: action", "controller", controllerName, "action", actionName, "duration", time.Since(started).String())
			}
		}
		return result, err
	}
}
