// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：response_test.go
// +----------------------------------------------------------------------

package response_test

import (
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/interfaces/response"
)

func TestFail(t *testing.T) {
	env, status := response.Fail(core.ErrBadRequest("bad", nil))
	if status != 400 || env.Code != 40000 || env.Message != "bad" {
		t.Fatalf("status=%d env=%+v", status, env)
	}

	env, status = response.Fail(nil)
	if status != 500 || env.Code != 50000 || env.Message != "internal server error" {
		t.Fatalf("generic status=%d env=%+v", status, env)
	}
}

func TestPageMeta(t *testing.T) {
	meta := response.NewPageMeta(5, 2, 2)
	if meta.Total != 5 || meta.Pages != 3 || meta.Page != 2 || meta.Size != 2 {
		t.Fatalf("meta=%+v", meta)
	}
}
