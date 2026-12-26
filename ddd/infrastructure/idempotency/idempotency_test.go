// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQL idempotency store tests
// +----------------------------------------------------------------------
package idempotency_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/ddd/infrastructure/idempotency"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

func TestSQLiteStoreAcquireRelease(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "idem.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.DB().Exec(`CREATE TABLE ddd_command_idempotency (idempotency_key TEXT PRIMARY KEY, expires_at INTEGER NOT NULL, created_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	store, err := idempotency.New(db, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	first, err := store.Acquire(ctx, "cmd-1", time.Minute)
	if err != nil || !first {
		t.Fatalf("first acquire=%v err=%v", first, err)
	}
	second, err := store.Acquire(ctx, "cmd-1", time.Minute)
	if err != nil || second {
		t.Fatalf("second acquire=%v err=%v", second, err)
	}
	if err := store.Release(ctx, "cmd-1"); err != nil {
		t.Fatal(err)
	}
	third, err := store.Acquire(ctx, "cmd-1", time.Minute)
	if err != nil || !third {
		t.Fatalf("third acquire=%v err=%v", third, err)
	}
}
