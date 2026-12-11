// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 第 8 轮缓存补全测试(统计/LRU/类型)
// +----------------------------------------------------------------------

package cache

import (
	"testing"
	"time"
)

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

func TestExpiredKeyRemovedFromIndex(t *testing.T) {
	s := NewSmap(nil).(*Smap)
	s.Set("k", "v", 0)
	s.mu.Lock()
	s.cache.Store("k", store{value: "v", ttl: 1, expire: time.Now().Add(-time.Second)})
	s.mu.Unlock()

	if _, ok := s.Get("k", nil); ok {
		t.Fatal("已过期 key 不应命中")
	}
	if stats := s.Stats(); stats.Items != 0 {
		t.Fatalf("过期 key 应同步清理索引, Items=%d", stats.Items)
	}
}

func TestTagIsolation(t *testing.T) {
	s := NewSmap(nil).(*Smap)
	s.Tag("userA").Set("a", 1, 0)
	s.Tag("userB").Set("b", 2, 0)

	s.TagClear("userA")
	if _, ok := s.Get("a", nil); ok {
		t.Error("userA 的 key 应被清理")
	}
	if _, ok := s.Get("b", nil); !ok {
		t.Error("userB 的 key 不应被清理")
	}
}

func TestTagViewNotMutateShared(t *testing.T) {
	s := NewSmap(nil).(*Smap)
	view := s.Tag("t1")
	view.Set("k", 1, 0)
	if len(s.tagNames) != 0 {
		t.Errorf("不应写入共享 tagNames, got %v", s.tagNames)
	}
	if _, ok := s.Get("k", nil); !ok {
		t.Error("key 应已写入")
	}
}
