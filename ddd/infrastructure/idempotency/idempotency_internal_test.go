// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Idempotency validation, dialect SQL and expiry tests
// +----------------------------------------------------------------------
package idempotency

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dbkit"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

type noDialectDB struct {
	core.Db
	db *sql.DB
}

func (n noDialectDB) DB() *sql.DB { return n.db }

func TestNewValidationAndDialectSQL(t *testing.T) {
	if _, err := New(nil, ""); err == nil {
		t.Fatal("nil db should fail")
	}
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "idem.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := New(db, "bad-table"); err == nil {
		t.Fatal("invalid table should fail")
	}
	if _, err := New(noDialectDB{db: db.DB()}, ""); err == nil {
		t.Fatal("unsupported dialect should fail")
	}
	for _, tc := range []struct {
		dialect dbkit.Dialect
		table   string
		key     string
	}{
		{dialect: dbkit.MySQLDialect{}, table: "`t`", key: "`idempotency_key`"},
		{dialect: dbkit.SQLServerDialect{}, table: "[t]", key: "[idempotency_key]"},
		{dialect: dbkit.SQLiteDialect{}, table: `"t"`, key: `"idempotency_key"`},
		{dialect: dbkit.PostgresDialect{}, table: `"t"`, key: `"idempotency_key"`},
	} {
		store := &Store{table: "t", dialect: tc.dialect}
		if got := store.tableSQL(); got != tc.table {
			t.Fatalf("%s tableSQL=%q, want %q", tc.dialect.Name(), got, tc.table)
		}
		if got := store.keySQL(); got != tc.key {
			t.Fatalf("%s keySQL=%q, want %q", tc.dialect.Name(), got, tc.key)
		}
	}
}

func TestIsDuplicateClassification(t *testing.T) {
	for _, message := range []string{"Duplicate entry", "UNIQUE constraint failed", "unique key violation"} {
		if !isDuplicate(errors.New(message)) {
			t.Fatalf("%q should be classified as duplicate", message)
		}
	}
	if isDuplicate(errors.New("connection refused")) {
		t.Fatal("unrelated error must not be a duplicate")
	}
}

func TestAcquireExpiryCompleteAndValidation(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "idem.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.DB().Exec(`CREATE TABLE ddd_command_idempotency (idempotency_key TEXT PRIMARY KEY, expires_at INTEGER NOT NULL, created_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	store, err := New(db, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if acquired, err := store.Acquire(ctx, "", time.Second); err == nil || acquired {
		t.Fatalf("empty key acquired=%v err=%v", acquired, err)
	}
	if acquired, err := store.Acquire(ctx, "k", 0); err == nil || acquired {
		t.Fatalf("zero ttl acquired=%v err=%v", acquired, err)
	}

	now := time.Now().Unix()
	if _, err := db.DB().Exec(`INSERT INTO ddd_command_idempotency (idempotency_key, expires_at, created_at) VALUES (?, ?, ?)`, "expired", now-10, now); err != nil {
		t.Fatal(err)
	}
	if acquired, err := store.Acquire(ctx, "expired", time.Minute); err != nil || !acquired {
		t.Fatalf("expired claim acquire=%v err=%v", acquired, err)
	}
	if acquired, err := store.Acquire(ctx, "expired", time.Minute); err != nil || acquired {
		t.Fatalf("active claim reacquire=%v err=%v", acquired, err)
	}
	// Sub-second TTL still grants at least one second of protection.
	if acquired, err := store.Acquire(ctx, "short", 500*time.Millisecond); err != nil || !acquired {
		t.Fatalf("short ttl acquire=%v err=%v", acquired, err)
	}
	if err := store.Complete(ctx, "short"); err != nil {
		t.Fatalf("Complete error=%v", err)
	}
	if err := store.Complete(nil, "short"); err != nil {
		t.Fatalf("Complete nil context error=%v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.Complete(cancelled, "short"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Complete cancelled error=%v", err)
	}
	if err := store.Release(ctx, "expired"); err != nil {
		t.Fatal(err)
	}
	if err := store.Release(nil, "short"); err != nil {
		t.Fatalf("Release nil context error=%v", err)
	}
}
