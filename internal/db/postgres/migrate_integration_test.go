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

package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm/migrate"
)

func TestPostgresMigrate(t *testing.T) {
	dsn := os.Getenv("LIONGO_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LIONGO_POSTGRES_DSN is not set")
	}
	database, err := New(map[string]any{"dsn": dsn, "schema": "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, table := range []string{"pg_mig_demo", "pg_mig_versions"} {
		_, _ = database.DB().Exec("DROP TABLE IF EXISTS " + table)
	}
	defer func() {
		for _, table := range []string{"pg_mig_demo", "pg_mig_versions"} {
			_, _ = database.DB().Exec("DROP TABLE IF EXISTS " + table)
		}
	}()

	runner, err := migrate.New(database, "pg_mig_versions")
	if err != nil {
		t.Fatal(err)
	}
	if err := runner.Add(migrate.Migration{
		ID: "001", Name: "create_demo",
		Up:   "CREATE TABLE pg_mig_demo (id BIGINT PRIMARY KEY, name VARCHAR(64) NOT NULL DEFAULT '')",
		Down: "DROP TABLE IF EXISTS pg_mig_demo",
	}); err != nil {
		t.Fatal(err)
	}
	if err := runner.Add(migrate.Migration{
		ID: "002", Name: "add_status",
		Up:   "ALTER TABLE pg_mig_demo ADD COLUMN status VARCHAR(32) NOT NULL DEFAULT ''",
		Down: "ALTER TABLE pg_mig_demo DROP COLUMN status",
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
