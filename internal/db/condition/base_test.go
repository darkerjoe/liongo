// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: base 条件字段父类测试(ColumnName/SetColumn 提升)
// +----------------------------------------------------------------------

package condition

import (
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestColumnNamePromoted(t *testing.T) {
	cases := []struct {
		name string
		cond interface{ ColumnName() string }
		want string
	}{
		{"expire", NewExpire[int]("age"), "age"},
		{"range", NewRange[int]("score"), "score"},
		{"range_time", NewRangeTime("created_at"), "created_at"},
		{"expire_time", NewExpireTime("updated_at"), "updated_at"},
	}
	for _, item := range cases {
		if got := item.cond.ColumnName(); got != item.want {
			t.Errorf("%s ColumnName = %q, want %q", item.name, got, item.want)
		}
	}

	// SetColumn 通过嵌入的 base 提升, 修改后应生效
	expire := NewExpire[int]("age")
	expire.SetColumn("age_new")
	if got := expire.ColumnName(); got != "age_new" {
		t.Errorf("SetColumn 后 ColumnName = %q", got)
	}
}

func TestConditionsImplementPorts(t *testing.T) {
	var _ core.DbCondition = NewExpire[int]("a")
	var _ core.DbCondition = NewRange[int]("b")
	var _ core.DbCondition = NewRangeTime("c")
	var _ core.DbCondition = NewExpireTime("d")

	var _ interface{ ColumnName() string } = NewExpire[int]("a")
	var _ interface{ ColumnName() string } = NewRange[int]("b")
	var _ interface{ ColumnName() string } = NewRangeTime("c")
	var _ interface{ ColumnName() string } = NewExpireTime("d")
}
