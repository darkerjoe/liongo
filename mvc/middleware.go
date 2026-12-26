// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC validation and request context helpers
// +----------------------------------------------------------------------
package mvc

import (
	"context"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/entry/api"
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

// requestWithContext keeps the api.Request contract while replacing Ctx with a
// tracing-aware context.
type requestWithContext struct {
	api.Request
	ctx context.Context
}

func (r requestWithContext) Ctx() context.Context { return r.ctx }

func isUnsafeMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "POST", "PUT", "PATCH", "DELETE":
		return true
	}
	return false
}
