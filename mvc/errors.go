// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC validation and error response helpers
// +----------------------------------------------------------------------
package mvc

import (
	"errors"
	"net/http"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/entry/api"
	"github.com/darkerjoe/liongo/mvc/view"
)

// ValidationError carries field-level validation failures.
type ValidationError struct {
	Fields core.FieldErrors
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Fields) == 0 {
		return "mvc: validation failed"
	}
	return "mvc: validation failed"
}

func statusOf(err error) int {
	var validation *ValidationError
	if errors.As(err, &validation) {
		return http.StatusUnprocessableEntity
	}
	return core.HTTPStatusOf(err)
}

func (d *Dispatcher) fail(req api.Request, res api.Response, status int, err error) {
	locale := ""
	if req != nil {
		locale = req.Lang()
	}
	var validation *ValidationError
	if errors.As(err, &validation) {
		status = http.StatusUnprocessableEntity
	}
	if appErr, ok := core.AsAppError(err); ok && appErr.HTTPStatus > 0 {
		status = appErr.HTTPStatus
	}

	message := core.HTTPErrorMessage(d.lang, locale, status)
	if status >= http.StatusInternalServerError {
		message = core.TranslateKey(d.lang, locale, core.ErrKeyInternal, "Internal Server Error")
		if err != nil && d.logger != nil {
			d.logger.Error("mvc: request failed", "status", status, "err", err.Error())
		}
	} else if validation != nil {
		message = core.TranslateKey(d.lang, locale, "validate.failed", "Validation failed")
	} else if err != nil {
		message = core.ErrorMessage(d.lang, locale, err)
	}
	if validation != nil {
		if renderer, ok := d.view.(view.ErrorDetailRenderer); ok {
			_ = renderer.RenderErrorDetail(req, res, status, message, validation.Fields)
			return
		}
	}

	if renderer, ok := d.view.(view.ErrorRenderer); ok {
		_ = renderer.RenderError(req, res, status, message)
		return
	}

	if view.WantsJSON(req) {
		res.SetHeaders("Content-Type", "application/json; charset=utf-8")
		res.SetCode(status)
		res.SetData(core.Envelope{Code: status * 100, Message: message, Data: nil, TraceID: api.TraceID(req)})
		_ = res.Send()
		return
	}

	res.SetHeaders("Content-Type", "text/plain; charset=utf-8")
	res.SetCode(status)
	res.SetData(message)
	_ = res.Send()
}
