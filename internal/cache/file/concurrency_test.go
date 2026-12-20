// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：concurrency_test.go
// +----------------------------------------------------------------------

package file_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/cache/file"
	"github.com/darkerjoe/liongo/v8/internal/filesystem/local"
)

func TestFileCacheConcurrentAccess(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := file.New(map[string]any{"__filesystem": fs, "prefix": "cache", "max_items": 16})
	if err != nil {
		t.Fatal(err)
	}
	setter, ok := cache.(core.CacheWithError)
	if !ok {
		t.Fatal("cache does not support TrySet")
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				key := fmt.Sprintf("key-%d-%d", worker, i%20)
				if err := setter.TrySet(key, i, 0); err != nil {
					errs <- err
					return
				}
				cache.Get(key, nil)
				if i%7 == 0 {
					cache.Del(key)
				}
			}
		}(worker)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if stats := cache.Stats(); stats.Items > 16 {
		t.Fatalf("items = %d, want <= 16", stats.Items)
	}
}
