// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MySQL checkpoint and lease tests
// +----------------------------------------------------------------------
package projection_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
)

func TestMySQLCheckpointsAndLease(t *testing.T) {
	dsn := os.Getenv("LIONGO_MYSQL_DSN")
	if dsn == "" {
		t.Skip("LIONGO_MYSQL_DSN is not set")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table := fmt.Sprintf("ddd_projection_checkpoints_test_%d", time.Now().UnixNano())
	if _, err := db.DB().Exec(strings.Replace(checkpointDDL, "ddd_projection_checkpoints", table, 1)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec("DROP TABLE IF EXISTS " + table)

	store, err := projection.NewMySQLCheckpoints(db, table)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if pos, err := store.Load(ctx, "p"); err != nil || pos != 0 {
		t.Fatalf("initial pos=%d err=%v", pos, err)
	}
	if err := store.Save(ctx, nil, "p", 5, ""); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(ctx, nil, "p", 3, ""); err != nil {
		t.Fatal(err)
	}
	if pos, _ := store.Load(ctx, "p"); pos != 5 {
		t.Fatalf("monotonic pos=%d, want 5", pos)
	}
	if claimed, err := store.Claim(ctx, "p", "owner-a", time.Minute); err != nil || !claimed {
		t.Fatalf("claim a=%v err=%v", claimed, err)
	}
	if claimed, _ := store.Claim(ctx, "p", "owner-b", time.Minute); claimed {
		t.Fatal("owner-b should not claim active lease")
	}
	if err := store.Save(ctx, nil, "p", 6, "owner-b"); !errors.Is(err, projection.ErrLeaseLost) {
		t.Fatalf("save wrong owner=%v", err)
	}
	if err := store.Save(ctx, nil, "p", 6, "owner-a"); err != nil {
		t.Fatal(err)
	}
	if err := store.Release(ctx, "p", "owner-a"); err != nil {
		t.Fatal(err)
	}
	if claimed, _ := store.Claim(ctx, "p", "owner-b", time.Minute); !claimed {
		t.Fatal("owner-b should claim after release")
	}
	if err := store.Reset(ctx, "p"); err != nil {
		t.Fatal(err)
	}
	if pos, _ := store.Load(ctx, "p"); pos != 0 {
		t.Fatalf("reset pos=%d, want 0", pos)
	}
}

const checkpointDDL = "CREATE TABLE IF NOT EXISTS `ddd_projection_checkpoints` (" +
	"`projection` VARCHAR(255) NOT NULL," +
	"`position` BIGINT NOT NULL DEFAULT 0," +
	"`lease_owner` VARCHAR(255) NOT NULL DEFAULT ''," +
	"`lease_until` DATETIME(6) NULL," +
	"`updated_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6)," +
	"PRIMARY KEY (`projection`)" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;"
