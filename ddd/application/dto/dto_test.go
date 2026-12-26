// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DTO pagination tests
// +----------------------------------------------------------------------
package dto

import "testing"

func TestPageRequestNormalize(t *testing.T) {
	page := (PageRequest{}).Normalize(20, 100)
	if page.Page != 1 || page.PageSize != 20 || page.Offset() != 0 || page.Limit() != 20 {
		t.Fatalf("page=%+v offset=%d", page, page.Offset())
	}
	page = (PageRequest{Page: 3, PageSize: 500}).Normalize(20, 100)
	if page.Page != 3 || page.PageSize != 100 || page.Offset() != 200 {
		t.Fatalf("page=%+v offset=%d", page, page.Offset())
	}
}
