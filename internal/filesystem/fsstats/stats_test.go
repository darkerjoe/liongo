// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：stats_test.go
// +----------------------------------------------------------------------

package fsstats

import (
	"errors"
	"testing"
)

func TestCounters(t *testing.T) {
	var counters Counters
	counters.Open(nil)
	counters.Read(10, nil)
	counters.Read(0, errors.New("read"))
	counters.Write(20, nil)
	counters.Write(0, errors.New("write"))
	counters.Remove(nil)
	counters.List(errors.New("list"))
	counters.Stat(nil)
	counters.Error()
	counters.Duration("open", 0.1)
	counters.Duration("open", -1)
	durations := counters.DrainFileSystemDurations()
	if len(durations["open"]) != 1 {
		t.Fatalf("durations=%v", durations)
	}
	stats := counters.Snapshot()
	if stats.Opens != 1 || stats.Reads != 2 || stats.Writes != 2 ||
		stats.Removes != 1 || stats.Lists != 1 || stats.Stats != 1 ||
		stats.Errors != 4 || stats.BytesRead != 10 || stats.BytesWritten != 20 {
		t.Fatalf("stats=%+v", stats)
	}
}
