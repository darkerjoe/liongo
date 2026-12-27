// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DTO pagination boundary tests
// +----------------------------------------------------------------------
package dto

import "testing"

func TestPageRequestEdgeCases(t *testing.T) {
	if offset, limit := (PageRequest{}).Offset(), (PageRequest{}).Limit(); offset != 0 || limit != 0 {
		t.Fatalf("zero page offset=%d limit=%d", offset, limit)
	}
	if offset := (PageRequest{PageSize: 5}).Offset(); offset != 0 {
		t.Fatalf("zero page offset=%d", offset)
	}
	if offset := (PageRequest{Page: 2}).Offset(); offset != 0 {
		t.Fatalf("zero page size offset=%d", offset)
	}
	normalized := (PageRequest{Page: -1, PageSize: -1}).Normalize(0, 0)
	if normalized.Page != 1 || normalized.PageSize != 20 {
		t.Fatalf("normalized defaults=%+v", normalized)
	}
	normalized = (PageRequest{Page: 2, PageSize: 500}).Normalize(10, 0)
	if normalized.Page != 2 || normalized.PageSize != 10 || normalized.Offset() != 10 || normalized.Limit() != 10 {
		t.Fatalf("normalized max=%+v", normalized)
	}
}
