// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/filesystem/fsstats/stats.go
// +----------------------------------------------------------------------

package fsstats

import (
	"sync"
	"sync/atomic"

	"github.com/darkerjoe/liongo/v8/core"
)

// Counters 是可嵌入驱动的并发安全累计统计。
type Counters struct {
	opens        atomic.Uint64
	reads        atomic.Uint64
	writes       atomic.Uint64
	removes      atomic.Uint64
	lists        atomic.Uint64
	statCalls    atomic.Uint64
	errors       atomic.Uint64
	bytesRead    atomic.Int64
	bytesWritten atomic.Int64
	mu           sync.Mutex
	durations    map[string][]float64
}

// Duration 记录一次操作耗时（秒）。
func (c *Counters) Duration(operation string, seconds float64) {
	if seconds < 0 {
		return
	}
	c.mu.Lock()
	if c.durations == nil {
		c.durations = make(map[string][]float64)
	}
	c.durations[operation] = append(c.durations[operation], seconds)
	c.mu.Unlock()
}

// DrainFileSystemDurations 取走自上次抓取以来的耗时样本。
func (c *Counters) DrainFileSystemDurations() map[string][]float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := c.durations
	c.durations = make(map[string][]float64)
	return out
}

func (c *Counters) Open(err error) {
	c.opens.Add(1)
	c.err(err)
}

func (c *Counters) Read(n int, err error) {
	c.reads.Add(1)
	if err != nil {
		c.err(err)
		return
	}
	c.bytesRead.Add(int64(n))
}

func (c *Counters) Write(n int64, err error) {
	c.writes.Add(1)
	if err != nil {
		c.err(err)
		return
	}
	c.bytesWritten.Add(n)
}

func (c *Counters) Remove(err error) {
	c.removes.Add(1)
	c.err(err)
}

func (c *Counters) List(err error) {
	c.lists.Add(1)
	c.err(err)
}

func (c *Counters) Stat(err error) {
	c.statCalls.Add(1)
	c.err(err)
}

func (c *Counters) Error() {
	c.errors.Add(1)
}

func (c *Counters) Snapshot() core.FileSystemStats {
	return core.FileSystemStats{
		Opens: c.opens.Load(), Reads: c.reads.Load(), Writes: c.writes.Load(),
		Removes: c.removes.Load(), Lists: c.lists.Load(), Stats: c.statCalls.Load(),
		Errors: c.errors.Load(), BytesRead: c.bytesRead.Load(), BytesWritten: c.bytesWritten.Load(),
	}
}

func (c *Counters) err(err error) {
	if err != nil {
		c.errors.Add(1)
	}
}
