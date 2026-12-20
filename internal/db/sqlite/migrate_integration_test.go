// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：migrate_integration_test.go
// +----------------------------------------------------------------------

package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm/migrate"
)

func TestSQLiteMigrate(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "migrate.db")
	database, err := New(map[string]any{"dsn": dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	runner, err := migrate.New(database, "mig_versions")
	if err != nil {
		t.Fatal(err)
	}
	if err := runner.Add(migrate.Migration{
		ID: "001", Name: "create_demo",
		Up:   "CREATE TABLE mig_demo (id INTEGER PRIMARY KEY, name TEXT NOT NULL DEFAULT '')",
		Down: "DROP TABLE IF EXISTS mig_demo",
	}); err != nil {
		t.Fatal(err)
	}
	if err := runner.Add(migrate.Migration{
		ID: "002", Name: "add_status",
		Up:   "ALTER TABLE mig_demo ADD COLUMN status TEXT NOT NULL DEFAULT ''",
		Down: "ALTER TABLE mig_demo DROP COLUMN status",
	}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	applied, err := runner.Up(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 2 {
		t.Fatalf("applied=%v", applied)
	}
	status, err := runner.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(status) != 2 || !status[0].Applied || !status[1].Applied {
		t.Fatalf("status=%+v", status)
	}
	reverted, err := runner.Down(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(reverted) != 1 || reverted[0] != "002" {
		t.Fatalf("reverted=%v", reverted)
	}
}
