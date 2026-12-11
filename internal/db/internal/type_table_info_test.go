// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: TableInfo 领域主键与字段长度测试
// +----------------------------------------------------------------------
package internal

import "testing"

func TestTableInfoUidAndLength(t *testing.T) {
	info := TableInfo{Columns: []TableColumns{
		{Name: "id", IsPk: true},
		{Name: "uid", IsId: true},
		{Name: "title", Leng: 64},
	}}
	if !info.HasUid() {
		t.Fatal("uid should be detected")
	}
	if length, ok := info.ColumnLeng("title"); !ok || length != 64 {
		t.Fatalf("length=%d ok=%v", length, ok)
	}
	if _, ok := info.ColumnLeng("missing"); ok {
		t.Fatal("missing column should not resolve")
	}
}
