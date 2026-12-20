// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：file_test.go
// +----------------------------------------------------------------------

package file_test

import (
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/cache/file"
	"github.com/darkerjoe/liongo/v8/internal/filesystem/local"
)

func newCache(t *testing.T) core.Cache {
	t.Helper()
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := file.New(map[string]any{"__filesystem": fs, "prefix": "cache"})
	if err != nil {
		t.Fatal(err)
	}
	return cache
}

func TestFileCacheBasic(t *testing.T) {
	cache := newCache(t)
	cache.Set("name", "joe", 0)
	value, ok := cache.Get("name", nil)
	if !ok || value != "joe" {
		t.Fatalf("value = %v, ok = %v", value, ok)
	}
	if _, ok := cache.Get("missing", "fallback"); ok {
		t.Fatal("missing should miss")
	}
	if value, ok := cache.Get("missing", "fallback"); value != "fallback" || ok {
		t.Fatalf("default = %v, ok = %v", value, ok)
	}
}

func TestFileCacheTTL(t *testing.T) {
	cache := newCache(t)
	cache.Set("short", "value", 1)
	if _, ok := cache.Get("short", nil); !ok {
		t.Fatal("fresh key missing")
	}
	time.Sleep(1100 * time.Millisecond)
	if _, ok := cache.Get("short", nil); ok {
		t.Fatal("expired key still exists")
	}
}

func TestFileCacheNumbersAndPush(t *testing.T) {
	cache := newCache(t)
	cache.Set("count", 1, 0)
	if next, ok := cache.Inc("count", 2); !ok || next != 3 {
		t.Fatalf("inc = %d, %v", next, ok)
	}
	if next, ok := cache.Dec("count", 1); !ok || next != 2 {
		t.Fatalf("dec = %v, %v", next, ok)
	}
	cache.Set("text", "a", 0)
	if !cache.Push("text", "b") {
		t.Fatal("push string failed")
	}
	if value, _ := cache.Get("text", nil); value != "ab" {
		t.Fatalf("text = %v", value)
	}
	cache.Set("list", []string{"a"}, 0)
	if !cache.Push("list", "b") {
		t.Fatal("push slice failed")
	}
	if value, _ := cache.Get("list", nil); len(value.([]string)) != 2 {
		t.Fatalf("list = %v", value)
	}
}

func TestFileCacheRememberPullTagClear(t *testing.T) {
	cache := newCache(t)
	value, newValue := cache.Remember("key", "first", 0)
	if !newValue || value != "first" {
		t.Fatalf("remember = %v, %v", value, newValue)
	}
	value, newValue = cache.Remember("key", "second", 0)
	if newValue || value != "first" {
		t.Fatalf("remember existing = %v, %v", value, newValue)
	}
	if value, ok := cache.Pull("key"); !ok || value != "first" {
		t.Fatalf("pull = %v, %v", value, ok)
	}
	if _, ok := cache.Get("key", nil); ok {
		t.Fatal("pull did not delete")
	}

	cache.Tag("group").Set("a", "1", 0)
	cache.Tag("group").Set("b", "2", 0)
	cache.TagClear("group")
	if _, ok := cache.Get("a", nil); ok {
		t.Fatal("tag clear did not delete a")
	}
	if _, ok := cache.Get("b", nil); ok {
		t.Fatal("tag clear did not delete b")
	}
}

func TestFileCacheMaxItems(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := file.New(map[string]any{"__filesystem": fs, "prefix": "cache", "max_items": 2})
	if err != nil {
		t.Fatal(err)
	}
	cache.Set("a", "1", 0)
	cache.Set("b", "2", 0)
	cache.Set("c", "3", 0)
	if _, ok := cache.Get("a", nil); ok {
		t.Fatal("oldest item should be evicted")
	}
	if _, ok := cache.Get("b", nil); !ok {
		t.Fatal("b should remain")
	}
	cache.Set("d", "4", 0)
	if _, ok := cache.Get("c", nil); ok {
		t.Fatal("least recently used item should be evicted")
	}
}

func TestFileCacheClearAndStats(t *testing.T) {
	cache := newCache(t)
	cache.Set("a", "1", 0)
	cache.Set("b", "2", 0)
	if stats := cache.Stats(); stats.Items != 2 {
		t.Fatalf("items = %d", stats.Items)
	}
	cache.Get("a", nil)
	cache.Get("missing", nil)
	stats := cache.Stats()
	if stats.Hits != 1 || stats.Misses != 1 {
		t.Fatalf("stats = %+v", stats)
	}
	cache.Clear()
	if _, ok := cache.Get("a", nil); ok {
		t.Fatal("clear did not remove a")
	}
	if stats := cache.Stats(); stats.Items != 0 {
		t.Fatalf("items after clear = %d", stats.Items)
	}
}
