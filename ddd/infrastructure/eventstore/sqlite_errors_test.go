// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQLite event store executor error tests
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

type eventstoreNoExecutorDB struct {
	core.Db
	db *sql.DB
}

func (d eventstoreNoExecutorDB) DB() *sql.DB       { return d.db }
func (eventstoreNoExecutorDB) DialectName() string { return "sqlite" }

func TestSQLiteStoreExecutorErrors(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "events.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	wrapper := eventstoreNoExecutorDB{Db: db, db: db.DB()}
	store, err := NewSQLite(wrapper, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := store.CurrentVersion(ctx, "root:task:1"); err == nil {
		t.Fatal("CurrentVersion without executor should fail")
	}
	if _, err := store.LatestPosition(ctx); err == nil {
		t.Fatal("LatestPosition without executor should fail")
	}
	if _, err := store.Read(ctx, 0, 10); err == nil {
		t.Fatal("Read without executor should fail")
	}
	if _, err := store.ReadStream(ctx, "root:task:1", 0, 10); err == nil {
		t.Fatal("ReadStream without executor should fail")
	}
	if _, err := store.Append(ctx, wrapper, "root:task:1", 0, []event.Envelope{envelope("e1", 1)}); err == nil {
		t.Fatal("Append without executor should fail")
	}
}
