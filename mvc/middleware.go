// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC action middleware and guard contracts
// +----------------------------------------------------------------------
package mvc

// ActionFunc is the executable controller action used by middleware.
type ActionFunc func(ctx *Context) (any, error)

// ActionMiddleware wraps the complete Before/action/After invocation.
type ActionMiddleware func(next ActionFunc) ActionFunc

// Guard rejects a request before the controller runs. Returning ErrHandled
// means the guard already wrote the response.
type Guard func(ctx *Context) error
