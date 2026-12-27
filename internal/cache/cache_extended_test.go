// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Cache conversion, tag view and pull/clear tests
// +----------------------------------------------------------------------
package cache

import (
	"testing"
)

func TestToIntConversions(t *testing.T) {
	valid := []any{int(1), int8(2), int16(3), int32(4), int64(5), uint(6), uint8(7), uint16(8), uint32(9), uint64(10), float32(11.9), float64(12.9), "13"}
	for i, value := range valid {
		got, ok := toInt(value)
		if !ok || got != i+1 {
			t.Fatalf("toInt(%#v)=(%d,%v), want %d", value, got, ok, i+1)
		}
	}
	if got, ok := toInt("not-a-number"); ok || got != 0 {
		t.Fatalf("toInt(invalid)=(%d,%v)", got, ok)
	}
	if got, ok := toInt(true); ok || got != 0 {
		t.Fatalf("toInt(bool)=(%d,%v)", got, ok)
	}
}

func TestToAnyConversions(t *testing.T) {
	if got, err := toAny[bool]("true"); err != nil || !got {
		t.Fatalf("toAny[bool](true)=(%v,%v)", got, err)
	}
	if _, err := toAny[bool]("not-bool"); err == nil {
		t.Fatal("invalid bool should fail")
	}
	if got, err := toAny[string]("text"); err != nil || got != "text" {
		t.Fatalf("toAny[string]=(%q,%v)", got, err)
	}
	if _, err := toAny[string](1); err == nil {
		t.Fatal("int to string should fail")
	}
	if got, err := toAny[int](7); err != nil || got != 7 {
		t.Fatalf("toAny[int]=(%d,%v)", got, err)
	}
	if _, err := toAny[int]("7"); err == nil {
		t.Fatal("string to int should fail")
	}
	// Unhandled target types return the zero value without an error.
	if got, err := toAny[float64](1.5); err != nil || got != 0 {
		t.Fatalf("toAny[float64]=(%v,%v)", got, err)
	}
}

func TestSmapTagViewsPullAndClear(t *testing.T) {
	cache := NewSmap(map[string]any{"max_items": "10"}).(*Smap)
	cache.Set("plain", "keep", 0)
	cache.Tag("first").Tag("second").Set("tagged", "value", 0)
	cache.Tags([]string{"third", "fourth"}).Set("tagged-2", "value-2", 0)

	if len(cache.tagStore["first"]) != 1 || len(cache.tagStore["second"]) != 1 {
		t.Fatalf("chained Tag did not record all tags: %v", cache.tagStore)
	}
	if len(cache.tagStore["third"]) != 1 || len(cache.tagStore["fourth"]) != 1 {
		t.Fatalf("Tags did not record all tags: %v", cache.tagStore)
	}
	cache.TagClear("first")
	if _, ok := cache.Get("tagged", nil); ok {
		t.Fatal("TagClear(first) should remove the tagged key")
	}
	if _, ok := cache.Get("tagged-2", nil); !ok {
		t.Fatal("unrelated tag should survive")
	}
	cache.TagClear("")
	if _, ok := cache.Get("tagged-2", nil); ok {
		t.Fatal("TagClear(empty) should remove every tagged key")
	}
	if _, ok := cache.Get("plain", nil); !ok {
		t.Fatal("untagged key should survive")
	}

	if value, ok := cache.Pull("plain"); !ok || value != "keep" {
		t.Fatalf("Pull(plain)=(%v,%v)", value, ok)
	}
	if _, ok := cache.Get("plain", nil); ok {
		t.Fatal("Pull should delete the key")
	}
	if value, ok := cache.Pull("missing"); ok || value != nil {
		t.Fatalf("Pull(missing)=(%v,%v)", value, ok)
	}

	cache.Set("other", 1, 0)
	cache.Clear()
	if stats := cache.Stats(); stats.Items != 0 {
		t.Fatalf("stats after Clear=%+v", stats)
	}
	if _, ok := cache.Get("other", nil); ok {
		t.Fatal("Clear should remove all values")
	}
	// A negative max_items behaves like an unbounded cache.
	unbounded := NewSmap(map[string]any{"max_items": -1}).(*Smap)
	unbounded.Set("a", 1, 0)
	if _, ok := unbounded.Get("a", nil); !ok {
		t.Fatal("unbounded cache should retain values")
	}
}
