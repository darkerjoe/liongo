// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 第 8 轮缓存补全测试(统计/LRU/类型)
// +----------------------------------------------------------------------
package cache

import "testing"

func TestSmapStatsAndLRU(t *testing.T) {
	s := NewSmap(map[string]any{"max_items": 2}).(*Smap)
	s.Set("a", 1, 0)
	s.Set("b", 2, 0)

	if _, ok := s.Get("a", nil); !ok {
		t.Fatal("a 应可读")
	}
	stats := s.Stats()
	if stats.Hits != 1 || stats.Items != 2 {
		t.Errorf("stats = %+v, want hits=1 items=2", stats)
	}

	// 超限写入应淘汰最旧的 a
	s.Set("c", 3, 0)
	if _, ok := s.Get("a", nil); ok {
		t.Error("a 应被淘汰")
	}
	if _, ok := s.Get("c", nil); !ok {
		t.Error("c 应存在")
	}
	if s.Stats().Evictions == 0 {
		t.Error("Evictions 应大于 0")
	}
}

func TestSmapPushStringSlice(t *testing.T) {
	s := NewSmap(nil).(*Smap)
	s.Set("tags", []string{"a"}, 0)
	if !s.Push("tags", "b") {
		t.Fatal("Push([]string) 应成功")
	}
	value, _ := s.Get("tags", nil)
	if got := value.([]string); len(got) != 2 || got[1] != "b" {
		t.Errorf("Push 后 = %v", got)
	}
}

func TestSmapIncFromString(t *testing.T) {
	s := NewSmap(nil).(*Smap)
	s.Set("n", "5", 0)
	value, ok := s.Inc("n", 1)
	if !ok || value != 6 {
		t.Errorf("Inc(string) = (%d,%v), want (6,true)", value, ok)
	}
}
