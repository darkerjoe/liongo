// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/api/session.go
// +----------------------------------------------------------------------

package api

import (
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
)

// SessionFactory creates a per-request session.
type SessionFactory func(req Request, config map[string]any) (core.Session, error)

var sessionStore = make(map[string]SessionFactory)

// RegisterSession registers a session component.
func RegisterSession(name string, factory SessionFactory) {
	if _, exists := sessionStore[name]; exists {
		panic(fmt.Sprintf("the Session component %s already registered", name))
	}
	sessionStore[name] = factory
}

// NewSession selects and creates a session component.
func NewSession(name string, req Request, config map[string]any) (core.Session, error) {
	if fn, ok := sessionStore[name]; ok {
		return fn(req, config)
	}
	return nil, fmt.Errorf("the Session component %s not found", name)
}

// TraceID extracts a trace ID from an API request.
func TraceID(req Request) string {
	if req == nil {
		return ""
	}
	return core.TraceIDFromHeader(req.Header())
}
