// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：filex_helpers_test.go
// +----------------------------------------------------------------------

package filex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFilexHelpers(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "app.json")
	if err := os.WriteFile(file, []byte(`{"name":"liongo"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if !FuncFileExists(file) {
		t.Fatal("file should exist")
	}
	if FuncFileExists(dir) {
		t.Fatal("directory should not be a file")
	}
	if !FuncIsFile(file) || !FuncIsDir(dir) {
		t.Fatal("file/dir detection failed")
	}
	if FuncIsFile(dir) || FuncIsDir(file) {
		t.Fatal("negative file/dir detection failed")
	}

	dirname, basename, extension, filename := FuncPathinfo(file)
	if dirname != dir || basename != "app.json" || extension != ".json" || filename != "app" {
		t.Fatalf("pathinfo = %q %q %q %q", dirname, basename, extension, filename)
	}

	result, err := FuncLoadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "app" || result.Type != "json" || string(result.Data) != `{"name":"liongo"}` {
		t.Fatalf("load = %+v", result)
	}
	if _, err := FuncLoadFile(dir); err == nil {
		t.Fatal("directory should not load as file")
	}

	results, err := FuncLoadDire(dir, "json", "")
	if err != nil || len(results) != 1 {
		t.Fatalf("load dir = %v, %v", results, err)
	}
	if _, err := FuncLoadDire(file, "", ""); err == nil {
		t.Fatal("file should not load as directory")
	}

	var parsed struct {
		Name string `json:"name"`
	}
	if err := FuncLoadParse(result.Data, &parsed); err != nil || parsed.Name != "liongo" {
		t.Fatalf("parse = %+v, %v", parsed, err)
	}
	if FuncSourcePath() == "" || FuncRutimePath() == "" {
		t.Fatal("runtime paths should not be empty")
	}
}
