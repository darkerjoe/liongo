// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：coverage_test.go
// +----------------------------------------------------------------------

package condition

import (
	"testing"
	"time"
)

func TestExpireBuildAndScope(t *testing.T) {
	cases := []struct {
		expir string
		value []int
		scope int
		want  bool
	}{
		{"eq", []int{2}, 2, true},
		{"ne", []int{2}, 3, true},
		{"lt", []int{2}, 1, true},
		{"lte", []int{2}, 2, true},
		{"gt", []int{2}, 3, true},
		{"gte", []int{2}, 2, true},
		{"in", []int{2, 3}, 2, false},
		{"", []int{2}, 2, true},
	}
	for _, item := range cases {
		cond := NewExpire[int]("age")
		cond.Expir = item.expir
		cond.Value = item.value
		_ = cond.BuildStrSql()
		_, _ = cond.BuildPreSql()
		if got := cond.Scope(item.scope); got != item.want {
			t.Errorf("%q Scope(%d) = %v, want %v", item.expir, item.scope, got, item.want)
		}
	}
	if got := NewExpire[int]("age").Scope(1); got {
		t.Error("empty expression should not match")
	}
}

func TestExpireStringLike(t *testing.T) {
	for _, expir := range []string{"like", "left_like", "right_like"} {
		cond := NewExpire[string]("name")
		cond.Expir = expir
		cond.Value = []string{"joe"}
		if got := cond.BuildStrSql(); got == "" {
			t.Errorf("%s statem empty", expir)
		}
		if _, params := cond.BuildPreSql(); len(params) == 0 {
			t.Errorf("%s params = %v", expir, params)
		}
	}
}

func TestRangeBuildAndScope(t *testing.T) {
	min, max := 2, 5
	cases := []struct {
		cond *Range[int]
		ok   []int
		bad  []int
	}{
		{&Range[int]{Min: &min, Max: &max}, []int{2, 4}, []int{1, 5}},
		{&Range[int]{Min: &min}, []int{2}, []int{1}},
		{&Range[int]{Max: &max}, []int{1, 4}, []int{5}},
		{&Range[int]{}, []int{1}, nil},
	}
	for _, item := range cases {
		item.cond.SetColumn("score")
		_ = item.cond.BuildStrSql()
		_, _ = item.cond.BuildPreSql()
		for _, value := range item.ok {
			if !item.cond.Scope(value) {
				t.Errorf("range should include %d", value)
			}
		}
		for _, value := range item.bad {
			if item.cond.Scope(value) {
				t.Errorf("range should exclude %d", value)
			}
		}
	}
}

func TestExpireTimeAndRangeTime(t *testing.T) {
	now := time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)
	et := NewExpireTime("created_at")
	et.Expir = "in"
	et.Value = []time.Time{now}
	if et.BuildStrSql() == "" {
		t.Fatal("expire time build failed")
	}
	if _, params := et.BuildPreSql(); len(params) == 0 {
		t.Fatalf("expire time params = %v", params)
	}
	et.Expir = "eq"
	if !et.Scope(now) {
		t.Fatal("expire time should match")
	}

	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)
	rt := NewRangeTime("created_at")
	rt.Min = &start
	rt.Max = &end
	if rt.BuildStrSql() == "" {
		t.Fatal("range time build failed")
	}
	if _, params := rt.BuildPreSql(); len(params) != 2 {
		t.Fatalf("range time params = %v", params)
	}
	if !rt.Scope(now) || rt.Scope(start.Add(-time.Minute)) || rt.Scope(end) {
		t.Fatal("range time scope failed")
	}

	var parsed ExpireTime
	if err := parsed.UnmarshalJSON([]byte(`{"value":"2026-12-08 01:02:03"}`)); err != nil || len(parsed.Value) != 1 {
		t.Fatalf("expire time unmarshal: %v, %v", parsed.Value, err)
	}
	var rangeParsed RangeTime
	if err := rangeParsed.UnmarshalJSON([]byte(`{"start":"2026-12-08 01:02:03","end":"2026-12-09 01:02:03"}`)); err != nil || rangeParsed.Min == nil || rangeParsed.Max == nil {
		t.Fatalf("range time unmarshal: %+v, %v", rangeParsed, err)
	}
}
