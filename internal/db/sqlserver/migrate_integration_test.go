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

package sqlserver

import (
	"context"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm/migrate"
)

func TestSQLServerMigrate(t *testing.T) {
	dsn := os.Getenv("LIONGO_SQLSERVER_DSN")
	if dsn == "" {
		t.Skip("LIONGO_SQLSERVER_DSN is not set")
	}
	database, err := New(map[string]any{"dsn": dsn, "schema": "dbo"})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, table := range []string{"ss_mig_demo", "ss_mig_versions"} {
		_, _ = database.DB().Exec("DROP TABLE IF EXISTS " + table)
	}
	defer func() {
		for _, table := range []string{"ss_mig_demo", "ss_mig_versions"} {
			_, _ = database.DB().Exec("DROP TABLE IF EXISTS " + table)
		}
	}()
	runner, err := migrate.New(database, "ss_mig_versions")
	if err != nil {
		t.Fatal(err)
	}
	if err := runner.Add(migrate.Migration{
		ID: "001", Name: "create_demo",
		Up:   "CREATE TABLE ss_mig_demo (id BIGINT PRIMARY KEY, name VARCHAR(64) NOT NULL DEFAULT '')",
		Down: "DROP TABLE IF EXISTS ss_mig_demo",
	}); err != nil {
		t.Fatal(err)
	}
	if err := runner.Add(migrate.Migration{
		ID: "002", Name: "add_status",
		Up: "ALTER TABLE ss_mig_demo ADD status VARCHAR(32) NOT NULL " +
			"CONSTRAINT df_ss_mig_demo_status DEFAULT ''",
		Down: "ALTER TABLE ss_mig_demo DROP CONSTRAINT df_ss_mig_demo_status; " +
			"ALTER TABLE ss_mig_demo DROP COLUMN status",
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
