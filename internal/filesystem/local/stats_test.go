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

package local

import (
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestFileSystemStats(t *testing.T) {
	fs, err := New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	local := fs.(*Local)
	if _, err := fs.Put("stats.txt", strings.NewReader("hello"), core.WithOverwrite()); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadFile("stats.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat("stats.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.ReadDir("."); err != nil {
		t.Fatal(err)
	}
	if err := fs.Remove("stats.txt"); err != nil {
		t.Fatal(err)
	}
	stats := local.FileSystemStats()
	if stats.Writes == 0 || stats.Reads == 0 || stats.Stats == 0 || stats.Lists == 0 || stats.Removes == 0 {
		t.Fatalf("stats = %+v", stats)
	}
	if stats.BytesWritten < 5 || stats.BytesRead < 5 {
		t.Fatalf("bytes = %+v", stats)
	}
}
