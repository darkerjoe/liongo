// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/observability/collector/collector.go
// +----------------------------------------------------------------------

package collector

import (
	"sync"

	"github.com/darkerjoe/liongo/v8/core"
)

// FileSystem 把 FileSystemStats 转成 Prometheus 指标。
type FileSystem struct {
	driver string
	fs     core.FileSystem

	mu   sync.Mutex
	last core.FileSystemStats
	seen bool
}

func NewFileSystem(driver string, fs core.FileSystem) *FileSystem {
	return &FileSystem{driver: driver, fs: fs}
}

func (c *FileSystem) CollectMetrics(m core.Metrics) {
	provider, ok := c.fs.(core.FileSystemStatsProvider)
	if !ok {
		return
	}
	current := provider.FileSystemStats()
	c.mu.Lock()
	previous := c.last
	first := !c.seen
	c.last = current
	c.seen = true
	c.mu.Unlock()
	if first {
		previous = core.FileSystemStats{}
	}
	tags := map[string]string{"driver": c.driver}
	counter := func(name string, current, previous uint64, extra map[string]string) {
		if current < previous {
			previous = 0
		}
		if delta := current - previous; delta > 0 {
			m.Counter(name, int64(delta), merge(tags, extra))
		}
	}
	counter("liongo_filesystem_operations_total", current.Opens, previous.Opens, map[string]string{"operation": "open"})
	counter("liongo_filesystem_operations_total", current.Reads, previous.Reads, map[string]string{"operation": "read"})
	counter("liongo_filesystem_operations_total", current.Writes, previous.Writes, map[string]string{"operation": "write"})
	counter("liongo_filesystem_operations_total", current.Removes, previous.Removes, map[string]string{"operation": "remove"})
	counter("liongo_filesystem_operations_total", current.Lists, previous.Lists, map[string]string{"operation": "list"})
	counter("liongo_filesystem_operations_total", current.Stats, previous.Stats, map[string]string{"operation": "stat"})
	counter("liongo_filesystem_errors_total", current.Errors, previous.Errors, nil)
	if current.BytesRead < previous.BytesRead {
		previous.BytesRead = 0
	}
	if delta := current.BytesRead - previous.BytesRead; delta > 0 {
		m.Counter("liongo_filesystem_bytes_total", delta, merge(tags, map[string]string{"direction": "read"}))
	}
	if current.BytesWritten < previous.BytesWritten {
		previous.BytesWritten = 0
	}
	if delta := current.BytesWritten - previous.BytesWritten; delta > 0 {
		m.Counter("liongo_filesystem_bytes_total", delta, merge(tags, map[string]string{"direction": "write"}))
	}
	if provider, ok := c.fs.(core.FileSystemDurationProvider); ok {
		for operation, samples := range provider.DrainFileSystemDurations() {
			for _, seconds := range samples {
				m.Histogram("liongo_filesystem_duration_seconds", seconds, merge(tags, map[string]string{"operation": operation}))
			}
		}
	}
}

// Cache 把 CacheStats 转成 Prometheus 指标。
type Cache struct {
	driver string
	cache  core.Cache

	mu   sync.Mutex
	last core.CacheStats
	seen bool
}

func NewCache(driver string, cache core.Cache) *Cache {
	return &Cache{driver: driver, cache: cache}
}

func (c *Cache) CollectMetrics(m core.Metrics) {
	stats := c.cache.Stats()
	c.mu.Lock()
	previous := c.last
	first := !c.seen
	c.last = stats
	c.seen = true
	c.mu.Unlock()
	if first {
		previous = core.CacheStats{}
	}
	tags := map[string]string{"driver": c.driver}
	if delta := counterDelta(uint64(stats.Hits), uint64(previous.Hits)); delta > 0 {
		m.Counter("liongo_cache_hits_total", int64(delta), tags)
	}
	if delta := counterDelta(uint64(stats.Misses), uint64(previous.Misses)); delta > 0 {
		m.Counter("liongo_cache_misses_total", int64(delta), tags)
	}
	if delta := counterDelta(uint64(stats.Evictions), uint64(previous.Evictions)); delta > 0 {
		m.Counter("liongo_cache_evictions_total", int64(delta), tags)
	}
	m.Gauge("liongo_cache_items", float64(stats.Items), tags)
	total := stats.Hits + stats.Misses
	ratio := 0.0
	if total > 0 {
		ratio = float64(stats.Hits) / float64(total)
	}
	m.Gauge("liongo_cache_hit_ratio", ratio, tags)
}

func counterDelta(current, previous uint64) uint64 {
	if current < previous {
		return 0
	}
	return current - previous
}

func merge(base, extra map[string]string) map[string]string {
	merged := make(map[string]string, len(base)+len(extra))
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range extra {
		merged[k] = v
	}
	return merged
}
