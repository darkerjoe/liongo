// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：collector_test.go
// +----------------------------------------------------------------------

package collector

import (
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/cache/file"
	"github.com/darkerjoe/liongo/v8/internal/filesystem/local"
)

type fakeMetrics struct {
	counters   map[string]float64
	gauges     map[string]float64
	histograms int
}

func newFakeMetrics() *fakeMetrics {
	return &fakeMetrics{counters: map[string]float64{}, gauges: map[string]float64{}}
}

func (m *fakeMetrics) Counter(name string, delta int64, tags map[string]string) {
	m.counters[name] += float64(delta)
}

func (m *fakeMetrics) Histogram(string, float64, map[string]string) {
	m.histograms++
}

func (m *fakeMetrics) Gauge(name string, value float64, tags map[string]string) {
	m.gauges[name] = value
}

func TestFileNameSystemCollector(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Put("a.txt", strings.NewReader("hello"), core.WithOverwrite()); err != nil {
		t.Fatal(err)
	}
	metrics := newFakeMetrics()
	collector := NewFileSystem("local", fs)
	collector.CollectMetrics(metrics)
	if metrics.counters["liongo_filesystem_operations_total"] == 0 {
		t.Fatalf("counters = %+v", metrics.counters)
	}
	if metrics.counters["liongo_filesystem_bytes_total"] < 5 {
		t.Fatalf("bytes = %+v", metrics.counters)
	}
	if metrics.histograms == 0 {
		t.Fatal("expected operation duration histogram samples")
	}
	collector.CollectMetrics(metrics)
}

func TestCacheCollector(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := file.New(map[string]any{"__filesystem": fs, "prefix": "cache"})
	if err != nil {
		t.Fatal(err)
	}
	cache.Set("a", "1", 0)
	cache.Get("a", nil)
	cache.Get("missing", nil)
	metrics := newFakeMetrics()
	NewCache("file", cache).CollectMetrics(metrics)
	if metrics.counters["liongo_cache_hits_total"] != 1 || metrics.counters["liongo_cache_misses_total"] != 1 {
		t.Fatalf("counters = %+v", metrics.counters)
	}
	if metrics.gauges["liongo_cache_items"] != 1 {
		t.Fatalf("gauges = %+v", metrics.gauges)
	}
}
