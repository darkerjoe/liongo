// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Cache counter, push and eviction edge tests
// +----------------------------------------------------------------------
package cache

import "testing"

func TestSmapCounterPushAndEvictEdges(t *testing.T) {
	cache := NewSmap(map[string]any{"max_items": 2}).(*Smap)
	cache.Tags([]string{"one"}).Tags([]string{"two"}).Set("tagged", "value", 0)
	if len(cache.tagStore["one"]) != 1 || len(cache.tagStore["two"]) != 1 {
		t.Fatalf("chained tags=%v", cache.tagStore)
	}

	if _, ok := cache.Inc("missing", 1); ok {
		t.Fatal("Inc on missing key should fail")
	}
	if _, ok := cache.Dec("missing", 1); ok {
		t.Fatal("Dec on missing key should fail")
	}
	cache.Set("text", "not-a-number", 0)
	if _, ok := cache.Inc("text", 1); ok {
		t.Fatal("Inc on non-numeric value should fail")
	}
	if _, ok := cache.Dec("text", 1); ok {
		t.Fatal("Dec on non-numeric value should fail")
	}

	if cache.Push("missing", "x") {
		t.Fatal("Push on missing key should fail")
	}
	if cache.Push("text", 1) {
		t.Fatal("Push non-string onto string should fail")
	}
	cache.Set("nums", []int{1}, 0)
	if !cache.Push("nums", 2) {
		t.Fatal("Push compatible slice should succeed")
	}
	if cache.Push("nums", "bad") {
		t.Fatal("Push incompatible slice element should fail")
	}
	if cache.Push("nums", int64(3)) {
		t.Fatal("Push incompatible value type should fail")
	}
	cache.Set("flag", true, 0)
	if cache.Push("flag", "x") {
		t.Fatal("Push on unsupported kind should fail")
	}

	// Fill beyond capacity: the oldest entries are evicted.
	cache.Set("a", 1, 0)
	cache.Set("b", 2, 0)
	cache.Set("c", 3, 0)
	if stats := cache.Stats(); stats.Items > 2 || stats.Evictions == 0 {
		t.Fatalf("stats after eviction=%+v", stats)
	}
}
