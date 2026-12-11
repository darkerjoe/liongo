// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 错误模型测试
// +----------------------------------------------------------------------

package core

import (
	"errors"
	"testing"
)

func TestAppErrorChain(t *testing.T) {
	base := errors.New("db down")
	err := ErrInternal("查询失败", base)

	if got := HTTPStatusOf(err); got != 500 {
		t.Errorf("HTTPStatusOf = %d, want 500", got)
	}
	if !errors.Is(err, base) {
		t.Error("errors.Is 应能命中底层错误")
	}
	appErr, ok := AsAppError(err)
	if !ok || appErr.Code != 50000 {
		t.Errorf("AsAppError = %+v, %v", appErr, ok)
	}
	if HTTPStatusOf(errors.New("plain")) != 500 {
		t.Error("普通错误应映射 500")
	}
}

func TestAppErrorConstructors(t *testing.T) {
	cases := []struct {
		err    *AppError
		status int
		code   int
	}{
		{ErrBadRequest("bad", nil), 400, 40000},
		{ErrUnauthorized("no", nil), 401, 40100},
		{ErrForbidden("deny", nil), 403, 40300},
		{ErrNotFound("none", nil), 404, 40400},
		{ErrConflict("dup", nil), 409, 40900},
	}
	for _, item := range cases {
		if item.err.HTTPStatus != item.status || item.err.Code != item.code {
			t.Errorf("%+v 期望 status=%d code=%d", item.err, item.status, item.code)
		}
	}
}
