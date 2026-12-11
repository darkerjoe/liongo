// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：envelope_test.go
// +----------------------------------------------------------------------

package core

import "testing"

func TestNewPageMeta(t *testing.T) {
	meta := NewPageMeta(5, 2, 2)
	if meta.Total != 5 || meta.Pages != 3 || meta.Page != 2 || meta.Size != 2 {
		t.Fatalf("meta = %+v", meta)
	}

	meta = NewPageMeta(0, 0, 0)
	if meta.Page != 1 || meta.Size != 20 || meta.Pages != 0 {
		t.Fatalf("defaults = %+v", meta)
	}
}
