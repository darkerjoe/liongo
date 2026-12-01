// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Smap 缓存驱动单元测试
// +----------------------------------------------------------------------
package cache

import (
	"testing"
	"time"
)

func TestSmapTTL(t *testing.T) {
	s := NewSmap(nil).(*Smap)

	s.Set("k60", "v60", 60)
	if v, ok := s.Get("k60", nil); !ok || v != "v60" {
		t.Fatalf("ttl=60 Get() = (%v,%v), want (v60,true)", v, ok)
	}

	s.Set("k0", "v0", 0)
	if v, ok := s.Get("k0", nil); !ok || v != "v0" {
		t.Fatalf("ttl=0 Get() = (%v,%v), want (v0,true)", v, ok)
	}

	s.Set("k1", "v1", 1)
	time.Sleep(1100 * time.Millisecond)
	if _, ok := s.Get("k1", nil); ok {
		t.Fatal("ttl=1 应已过期, 但仍可读")
	}
}

func TestSmapTagClear(t *testing.T) {
	s := NewSmap(nil).(*Smap)

	s.Tag("user").Set("u:1", "joe", 0)
	s.Tag("user").Set("u:2", "tom", 0)
	if _, ok := s.Get("u:1", nil); !ok {
		t.Fatal("u:1 应可读")
	}
	s.TagClear("user")
	if _, ok := s.Get("u:1", nil); ok {
		t.Error("TagClear 后 u:1 应不可读")
	}
	if _, ok := s.Get("u:2", nil); ok {
		t.Error("TagClear 后 u:2 应不可读")
	}
}

func TestSmapDelRemovesTag(t *testing.T) {
	s := NewSmap(nil).(*Smap)

	s.Tag("order").Set("o:1", 1, 0)
	s.Del("o:1")
	if _, ok := s.Get("o:1", nil); ok {
		t.Error("Del 后 o:1 应不可读")
	}
	for _, key := range s.tagStore["order"] {
		if key == "o:1" {
			t.Error("Del 后标签索引中仍残留 o:1")
		}
	}
}

func TestSmapRemember(t *testing.T) {
	s := NewSmap(nil).(*Smap)

	actual, isNew := s.Remember("rk", "first", 0)
	if !isNew || actual != "first" {
		t.Fatalf("首次 Remember() = (%v,%v), want (first,true)", actual, isNew)
	}
	actual, isNew = s.Remember("rk", "second", 0)
	if isNew || actual != "first" {
		t.Fatalf("二次 Remember() = (%v,%v), want (first,false)", actual, isNew)
	}
}

func TestSmapPushAndCounter(t *testing.T) {
	s := NewSmap(nil).(*Smap)

	s.Set("str", "a", 0)
	if !s.Push("str", "b") {
		t.Fatal("Push(string) 应成功")
	}
	if v, _ := s.Get("str", nil); v != "ab" {
		t.Errorf("Push 后 = %v, want ab", v)
	}

	s.Set("cnt", 1, 0)
	if v, ok := s.Inc("cnt", 2); !ok || v != 3 {
		t.Errorf("Inc() = (%v,%v), want (3,true)", v, ok)
	}
	if v, ok := s.Dec("cnt", 1); !ok || v != 2 {
		t.Errorf("Dec() = (%v,%v), want (2,true)", v, ok)
	}
}
