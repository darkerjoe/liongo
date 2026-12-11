// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：exit_test.go
// +----------------------------------------------------------------------

package core

import (
	"errors"
	"testing"
)

func TestExitError(t *testing.T) {
	want := errors.New("boom")
	err := &ExitError{Code: 2, Err: want}
	if err.Error() != "boom" || err.ExitCode() != 2 || !errors.Is(err, want) {
		t.Fatalf("err=%v code=%d", err, err.ExitCode())
	}
}
