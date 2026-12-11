// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：dbkit/pool.go
// +----------------------------------------------------------------------

package dbkit

import (
	"database/sql"
	"strconv"
	"time"
)

// PoolConfig is the portable database/sql pool configuration.
// Zero values keep database/sql defaults.
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// PoolConfigFromMap reads max_open_conns, max_idle_conns and
// conn_max_lifetime_seconds from a driver config map.
func PoolConfigFromMap(raw map[string]any) PoolConfig {
	return PoolConfig{
		MaxOpenConns:    intOption(raw["max_open_conns"]),
		MaxIdleConns:    intOption(raw["max_idle_conns"]),
		ConnMaxLifetime: time.Duration(intOption(raw["conn_max_lifetime_seconds"])) * time.Second,
	}
}

func intOption(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, _ := strconv.Atoi(typed)
		return parsed
	default:
		return 0
	}
}

// ApplyPool applies non-zero pool settings to db.
func ApplyPool(db *sql.DB, cfg PoolConfig) {
	if db == nil {
		return
	}
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
}
