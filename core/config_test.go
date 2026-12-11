// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：config_test.go
// +----------------------------------------------------------------------

package core

import "testing"

func TestConfigSetDeepMerge(t *testing.T) {
	var cfg Config
	cfg.Set(map[string]any{
		"db": map[string]any{"host": "127.0.0.1", "port": 3306},
	})
	cfg.Set(map[string]any{
		"db": map[string]any{"port": 3307},
	})

	if got := cfg.Get("db.host", nil); got != "127.0.0.1" {
		t.Fatalf("db.host = %v, want 127.0.0.1", got)
	}
	if got := cfg.Get("db.port", nil); got != 3307 {
		t.Fatalf("db.port = %v, want 3307", got)
	}
}

func TestConfigSetZeroOverride(t *testing.T) {
	var cfg Config
	cfg.Set(map[string]any{"enabled": true, "limit": 10})
	cfg.Set(map[string]any{"enabled": false, "limit": 0})

	if got := cfg.Get("enabled", nil); got != false {
		t.Fatalf("enabled = %v, want false", got)
	}
	if got := cfg.Get("limit", nil); got != 0 {
		t.Fatalf("limit = %v, want 0", got)
	}
}
