// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：layout_test.go
// +----------------------------------------------------------------------

package liongo

import (
	"os"
	"testing"
)

func TestRootLayout(t *testing.T) {
	allowed := map[string]bool{
		".git": true, ".github": true, ".githooks": true,
		"cmd": true, "core": true, "dbkit": true, "ddd": true,
		"dev": true, "internal": true, "mcpclient": true, "mvc": true, "ops": true,
		"orm": true, "translation": true,
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if !allowed[entry.Name()] {
			t.Errorf("unexpected root directory %q; put it under internal/, dev/, ops/ or cmd/", entry.Name())
		}
	}
	for _, legacy := range []string{"bench", "examples", "scripts", "migrations"} {
		if _, err := os.Stat(legacy); err == nil {
			t.Errorf("legacy root directory %q must not exist", legacy)
		}
	}
}
