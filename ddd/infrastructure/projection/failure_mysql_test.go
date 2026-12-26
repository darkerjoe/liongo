// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL projection failure store tests
// +----------------------------------------------------------------------
package projection_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
)

func TestMySQLFailures(t *testing.T) {
	dsn := os.Getenv("LIONGO_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LIONGO_MYSQL_DSN is not set")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table := fmt.Sprintf("ddd_projection_failures_test_%d", time.Now().UnixNano())
	if _, err := db.DB().Exec(strings.Replace(failureDDL, "ddd_projection_failures", table, 1)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec("DROP TABLE IF EXISTS " + table)

	store, err := projection.NewMySQLFailures(db, table)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	failure := projection.Failure{
		Projection: "p", Position: 7, EventID: "e7", Attempts: 3, Error: "boom",
		FailedAt: time.Now().UTC(),
	}
	if err := store.Record(ctx, nil, failure); err != nil {
		t.Fatal(err)
	}
	list, err := store.List(ctx, "p", 10)
	if err != nil || len(list) != 1 || list[0].EventID != "e7" {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	if err := store.Clear(ctx, "p", 7); err != nil {
		t.Fatal(err)
	}
	if list, _ := store.List(ctx, "p", 10); len(list) != 0 {
		t.Fatalf("after clear list=%+v", list)
	}
}

const failureDDL = "CREATE TABLE IF NOT EXISTS `ddd_projection_failures` (" +
	"`projection` VARCHAR(255) NOT NULL," +
	"`position` BIGINT NOT NULL," +
	"`event_id` CHAR(36) NOT NULL," +
	"`attempts` INT NOT NULL DEFAULT 0," +
	"`error` TEXT NOT NULL," +
	"`failed_at` DATETIME(6) NOT NULL," +
	"PRIMARY KEY (`projection`, `position`)" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;"
