// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Idempotency supported dialect construction tests
// +----------------------------------------------------------------------
package idempotency

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

type dialectIdempotencyDB struct {
	core.Db
	db      *sql.DB
	dialect string
}

func (d dialectIdempotencyDB) DB() *sql.DB         { return d.db }
func (d dialectIdempotencyDB) DialectName() string { return d.dialect }

func TestNewSupportedDialects(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "idem.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, dialect := range []string{"mysql", "postgres", "sqlite", "sqlserver"} {
		wrapper := dialectIdempotencyDB{Db: db, db: db.DB(), dialect: dialect}
		store, err := New(wrapper, "")
		if err != nil {
			t.Fatalf("%s store error=%v", dialect, err)
		}
		if store.tableSQL() == "" || store.keySQL() == "" {
			t.Fatalf("%s store SQL identifiers are empty", dialect)
		}
	}
}
