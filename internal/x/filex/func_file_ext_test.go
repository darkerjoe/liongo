// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 文件扩展名边界测试
// +----------------------------------------------------------------------

package filex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFuncFileExtNoExtension(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := FuncFileExt(path); got != "" {
		t.Fatalf("无后缀文件应返回空串, got %q", got)
	}
}

func TestFuncFileExtNormal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	if err := os.WriteFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := FuncFileExt(path); got != "log" {
		t.Fatalf("got %q, want log", got)
	}
}
