// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：pool_test.go
// +----------------------------------------------------------------------

package dbkit

import (
	"testing"
	"time"
)

func TestPoolConfigFromMap(t *testing.T) {
	cfg := PoolConfigFromMap(map[string]any{
		"max_open_conns":            10,
		"max_idle_conns":            "5",
		"conn_max_lifetime_seconds": float64(30),
	})
	if cfg.MaxOpenConns != 10 || cfg.MaxIdleConns != 5 {
		t.Fatalf("cfg=%+v", cfg)
	}
	if cfg.ConnMaxLifetime != 30*time.Second {
		t.Fatalf("lifetime=%s", cfg.ConnMaxLifetime)
	}
}
