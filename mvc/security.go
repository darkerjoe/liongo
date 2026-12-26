// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC security extension points
// +----------------------------------------------------------------------
package mvc

import (
	"strings"

	"github.com/darkerjoe/liongo/core"
)

// Security provides application-level session, authentication, authorization
// and CSRF extension points without coupling MVC to an identity system.
type Security struct {
	// Session loads the current request session.
	Session      func(ctx *Context) (core.Session, error)
	Authenticate func(ctx *Context) error
	Authorize    func(ctx *Context) error
	CSRF         func(ctx *Context) error
}

func isUnsafeMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "POST", "PUT", "PATCH", "DELETE":
		return true
	}
	return false
}

func (d *Dispatcher) applySecurity(ctx *Context) error {
	if d.security == nil {
		return nil
	}
	if d.security.Session != nil {
		session, err := d.security.Session(ctx)
		if err != nil {
			return err
		}
		ctx.Session = session
	}
	if d.security.Authenticate != nil {
		if err := d.security.Authenticate(ctx); err != nil {
			return err
		}
	}
	if isUnsafeMethod(ctx.Request.Method()) && d.security.CSRF != nil {
		if err := d.security.CSRF(ctx); err != nil {
			return err
		}
	}
	if d.security.Authorize != nil {
		if err := d.security.Authorize(ctx); err != nil {
			return err
		}
	}
	return nil
}
