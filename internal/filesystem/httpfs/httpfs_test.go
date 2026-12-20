// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：httpfs_test.go
// +----------------------------------------------------------------------

package httpfs

import (
	"io"
	"testing"

	"github.com/darkerjoe/liongo/v8/internal/filesystem/local"
)

func TestHTTPFileSystem(t *testing.T) {
	fs, err := local.New(map[string]any{"root": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if err := fs.MkdirAll("dir", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile("dir/a.txt", []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := New(fs)
	dir, err := adapter.Open("/dir")
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	entries, err := dir.Readdir(-1)
	if err != nil || len(entries) != 1 || entries[0].Name() != "a.txt" {
		t.Fatalf("entries = %v, err = %v", entries, err)
	}
	file, err := adapter.Open("/dir/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.Size() != 5 {
		t.Fatalf("info = %v, err = %v", info, err)
	}
	data, err := io.ReadAll(file)
	if err != nil || string(data) != "hello" {
		t.Fatalf("data = %q, err = %v", data, err)
	}
}
