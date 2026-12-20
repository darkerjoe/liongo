// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：migrate_test.go
// +----------------------------------------------------------------------

package migrate_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/envx"
	"github.com/darkerjoe/liongo/v8/orm/migrate"
)

var testDB core.Db

func TestMain(m *testing.M) {
	dsn := envx.String("LIONGO_MYSQL_DSN", "")
	if dsn == "" {
		println("skip migrate tests: set LIONGO_MYSQL_DSN")
		os.Exit(0)
	}
	ins, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		println("skip migrate tests: " + err.Error())
		os.Exit(0)
	}
	testDB = ins
	code := m.Run()
	for _, table := range []string{"mig_demo", "mig_versions", "mig_versions_b", "mig_versions_fs"} {
		_, _ = testDB.DB().Exec("DROP TABLE IF EXISTS " + table)
	}
	_ = testDB.Close()
	os.Exit(code)
}

func clean(t *testing.T, versions string) {
	t.Helper()
	for _, table := range []string{"mig_demo", versions} {
		if _, err := testDB.DB().Exec("DROP TABLE IF EXISTS " + table); err != nil {
			t.Fatal(err)
		}
	}
}

func runner(t *testing.T, versions string) *migrate.Runner {
	t.Helper()
	r, err := migrate.New(testDB, versions)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func baseMigrations(t *testing.T, r *migrate.Runner) {
	t.Helper()
	if err := r.Add(migrate.Migration{
		ID: "001", Name: "create_demo",
		Up:   "CREATE TABLE mig_demo (id BIGINT NOT NULL, name VARCHAR(64) NOT NULL DEFAULT '', PRIMARY KEY (id));",
		Down: "DROP TABLE IF EXISTS mig_demo;",
	}); err != nil {
		t.Fatal(err)
	}
	if err := r.Add(migrate.Migration{
		ID: "002", Name: "add_status",
		Up:   "ALTER TABLE mig_demo ADD COLUMN status VARCHAR(32) NOT NULL DEFAULT '';",
		Down: "ALTER TABLE mig_demo DROP COLUMN status;",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestUpStatusDown(t *testing.T) {
	clean(t, "mig_versions")
	r := runner(t, "mig_versions")
	baseMigrations(t, r)
	ctx := context.Background()

	applied, err := r.Up(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 2 {
		t.Fatalf("applied = %v", applied)
	}
	if _, err := testDB.DB().Exec("INSERT INTO mig_demo (id, name, status) VALUES (1, 'x', 'todo')"); err != nil {
		t.Fatal(err)
	}

	statuses, err := r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 2 || !statuses[0].Applied || !statuses[1].Applied || !statuses[0].ChecksumOK {
		t.Fatalf("status = %+v", statuses)
	}

	again, err := r.Up(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("重复 Up 不应执行: %v", again)
	}

	reverted, err := r.Down(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(reverted) != 1 || reverted[0] != "002" {
		t.Fatalf("reverted = %v", reverted)
	}
	statuses, err = r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if statuses[1].Applied {
		t.Fatal("002 应已回滚")
	}

	if _, err := r.Down(ctx, 1); err != nil {
		t.Fatal(err)
	}
	statuses, err = r.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if statuses[0].Applied {
		t.Fatal("001 应已回滚")
	}
}

func TestLockTimeout(t *testing.T) {
	clean(t, "mig_versions_lock")
	ctx := context.Background()

	conn, err := testDB.DB().Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	lockName := "liongo_migrate_mig_versions_lock"
	var got int
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK(?, 1)", lockName).Scan(&got); err != nil || got != 1 {
		t.Fatalf("hold lock: got=%d err=%v", got, err)
	}
	defer conn.ExecContext(ctx, "SELECT RELEASE_LOCK(?)", lockName)

	r, err := migrate.NewWithOptions(testDB, migrate.Options{
		Table:       "mig_versions_lock",
		LockTimeout: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Add(migrate.Migration{ID: "001", Up: "SELECT 1", Down: "SELECT 1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Up(ctx); err == nil || !strings.Contains(err.Error(), "lock") {
		t.Fatalf("expected lock timeout, got %v", err)
	}
}

func TestChecksumMismatch(t *testing.T) {
	clean(t, "mig_versions_b")
	r := runner(t, "mig_versions_b")
	if err := r.Add(migrate.Migration{ID: "001", Name: "one", Up: "CREATE TABLE mig_demo (id BIGINT PRIMARY KEY)", Down: "DROP TABLE mig_demo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Up(context.Background()); err != nil {
		t.Fatal(err)
	}

	changed := runner(t, "mig_versions_b")
	if err := changed.Add(migrate.Migration{ID: "001", Name: "one", Up: "CREATE TABLE mig_demo (id BIGINT PRIMARY KEY, name VARCHAR(10))", Down: "DROP TABLE mig_demo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := changed.Up(context.Background()); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("err = %v", err)
	}
}

func TestAddFSAndMissingDown(t *testing.T) {
	clean(t, "mig_versions_fs")
	fsys := fstest.MapFS{
		"migrations/001_init.up.sql":   &fstest.MapFile{Data: []byte("CREATE TABLE mig_demo (id BIGINT PRIMARY KEY);")},
		"migrations/001_init.down.sql": &fstest.MapFile{Data: []byte("DROP TABLE mig_demo;")},
		"migrations/002_more.up.sql":   &fstest.MapFile{Data: []byte("ALTER TABLE mig_demo ADD COLUMN status VARCHAR(8);")},
		"migrations/002_more.down.sql": &fstest.MapFile{Data: []byte("ALTER TABLE mig_demo DROP COLUMN status;")},
	}
	r := runner(t, "mig_versions_fs")
	if err := r.AddFS(fsys, "migrations"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Up(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Down(context.Background(), 2); err != nil {
		t.Fatal(err)
	}

	missing := runner(t, "mig_versions_fs")
	if err := missing.Add(migrate.Migration{ID: "001", Up: "SELECT 1", Down: "SELECT 1"}); err != nil {
		t.Fatal(err)
	}
	if err := missing.Add(migrate.Migration{ID: "002", Up: "SELECT 1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := missing.Up(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := missing.Down(context.Background(), 1); err == nil {
		t.Fatal("缺少 Down 应报错")
	}
}
