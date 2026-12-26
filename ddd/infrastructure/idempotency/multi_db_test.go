// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Multi-database idempotency store integration tests
// +----------------------------------------------------------------------
package idempotency_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/infrastructure/idempotency"
	"github.com/darkerjoe/liongo/internal/db/postgres"
	"github.com/darkerjoe/liongo/internal/db/sqlserver"
)

func TestMySQLStoreAcquireRelease(t *testing.T) {
	dsn := os.Getenv("LIONGO_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LIONGO_MYSQL_DSN is not set")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table := fmt.Sprintf("ddd_command_idempotency_%d", time.Now().UnixNano())
	runStoreTest(t, db, table, "CREATE TABLE `"+table+"` (`idempotency_key` VARCHAR(255) PRIMARY KEY, `expires_at` BIGINT NOT NULL, `created_at` BIGINT NOT NULL)", "DROP TABLE IF EXISTS `"+table+"`")
}

func TestPostgresStoreAcquireRelease(t *testing.T) {
	dsn := os.Getenv("LIONGO_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LIONGO_POSTGRES_DSN is not set")
	}
	db, err := postgres.New(map[string]any{"dsn": dsn, "schema": "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table := fmt.Sprintf("ddd_command_idempotency_%d", time.Now().UnixNano())
	runStoreTest(t, db, table, "CREATE TABLE "+table+" (idempotency_key VARCHAR(255) PRIMARY KEY, expires_at BIGINT NOT NULL, created_at BIGINT NOT NULL)", "DROP TABLE IF EXISTS "+table)
}

func TestSQLServerStoreAcquireRelease(t *testing.T) {
	dsn := os.Getenv("LIONGO_SQLSERVER_DSN")
	if dsn == "" {
		t.Skip("LIONGO_SQLSERVER_DSN is not set")
	}
	db, err := sqlserver.New(map[string]any{"dsn": dsn, "schema": "dbo"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table := fmt.Sprintf("ddd_command_idempotency_%d", time.Now().UnixNano())
	runStoreTest(t, db, table, "CREATE TABLE ["+table+"] ([idempotency_key] NVARCHAR(255) PRIMARY KEY, [expires_at] BIGINT NOT NULL, [created_at] BIGINT NOT NULL)", "DROP TABLE IF EXISTS ["+table+"]")
}

func runStoreTest(t *testing.T, db core.Db, table, createSQL, dropSQL string) {
	t.Helper()
	if _, err := db.DB().Exec(strings.TrimSpace(createSQL)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec(dropSQL)
	store, err := idempotency.New(db, table)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	first, err := store.Acquire(ctx, "multi-db-1", time.Minute)
	if err != nil || !first {
		t.Fatalf("first acquire=%v err=%v", first, err)
	}
	second, err := store.Acquire(ctx, "multi-db-1", time.Minute)
	if err != nil || second {
		t.Fatalf("second acquire=%v err=%v", second, err)
	}
	if err := store.Release(ctx, "multi-db-1"); err != nil {
		t.Fatal(err)
	}
	third, err := store.Acquire(ctx, "multi-db-1", time.Minute)
	if err != nil || !third {
		t.Fatalf("third acquire=%v err=%v", third, err)
	}
}
