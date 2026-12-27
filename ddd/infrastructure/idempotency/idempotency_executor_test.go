// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Idempotency executor and missing table error tests
// +----------------------------------------------------------------------
package idempotency

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

type noSQLExecutorDB struct {
	core.Db
	db *sql.DB
}

func (n noSQLExecutorDB) DB() *sql.DB         { return n.db }
func (n noSQLExecutorDB) DialectName() string { return "sqlite" }

func TestIdempotencyExecutorAndSQLiteErrors(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "idem.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	store, err := New(noSQLExecutorDB{Db: db, db: db.DB()}, "")
	if err != nil {
		t.Fatalf("New with no-executor wrapper: %v", err)
	}
	if _, err := store.Acquire(ctx, "key", time.Second); err == nil {
		t.Fatal("Acquire without SQL executor should fail")
	}
	if err := store.Release(ctx, "key"); err == nil {
		t.Fatal("Release without SQL executor should fail")
	}

	missingTable, err := New(db, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := missingTable.Acquire(ctx, "key", time.Second); err == nil {
		t.Fatal("Acquire on missing table should fail")
	}
	if err := missingTable.Release(ctx, "key"); err == nil {
		t.Fatal("Release on missing table should fail")
	}
}
