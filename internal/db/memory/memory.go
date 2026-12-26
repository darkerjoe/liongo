// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: In-process memory DB driver backed by shared-cache SQLite
// +----------------------------------------------------------------------
package memory

import (
	"fmt"
	"sync/atomic"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dbkit"
	"github.com/darkerjoe/liongo/internal/db"
	_ "modernc.org/sqlite"
)

var sequence atomic.Uint64

func init() {
	core.RegisterDb("memory", New)
}

// New creates an isolated in-process database. The SQLite shared-cache URI
// keeps every connection pointed at the same ephemeral database; it disappears
// when Close is called and no other connection remains.
func New(raw map[string]any) (core.Db, error) {
	name, _ := raw["name"].(string)
	if name == "" {
		name = fmt.Sprintf("liongo-memory-%d", sequence.Add(1))
	}
	dsn := "file:" + name + "?mode=memory&cache=shared"
	return db.NewSQLWithPool("sqlite", dsn, "", dbkit.SQLiteDialect{}, dbkit.PoolConfigFromMap(raw))
}
