// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package sqlite registers the SQLite core.Db driver.
// +----------------------------------------------------------------------

// Package sqlite registers the SQLite core.Db driver.
package sqlite

import (
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/dbkit"
	"github.com/darkerjoe/liongo/v8/internal/db"
	_ "modernc.org/sqlite"
)

func init() {
	core.RegisterDb("sqlite", New)
}

// New 创建 SQLite 驱动；dsn 推荐使用文件路径或 file: URI。
func New(raw map[string]any) (core.Db, error) {
	var dsn string
	for key, value := range raw {
		if strings.EqualFold(key, "dsn") {
			dsn, _ = value.(string)
		}
	}
	if dsn == "" {
		return nil, fmt.Errorf("db: sqlite dsn is required")
	}
	return db.NewSQLWithPool("sqlite", dsn, "", dbkit.SQLiteDialect{}, dbkit.PoolConfigFromMap(raw))
}
