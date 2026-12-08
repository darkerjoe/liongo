package file_test

import (
	"testing"

	"github.com/darkerjoe/liongo/internal/cache/file"
	"github.com/darkerjoe/liongo/internal/filesystem/local"
)

func BenchmarkFileCacheSetGet(b *testing.B) {
	fs, err := local.New(map[string]any{"root": b.TempDir()})
	if err != nil {
		b.Fatal(err)
	}
	cache, err := file.New(map[string]any{"__filesystem": fs, "prefix": "cache"})
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Set("bench", "value", 0)
		if _, ok := cache.Get("bench", nil); !ok {
			b.Fatal("cache miss")
		}
	}
}
