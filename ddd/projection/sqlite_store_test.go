// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQLite checkpoint and failure store tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

func TestSQLiteCheckpointsAndFailures(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "projection.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	checkpointTable := "ddd_projection_checkpoints"
	failureTable := "ddd_projection_failures"
	if _, err := db.DB().Exec(sqliteCheckpointDDL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(sqliteFailureDDL); err != nil {
		t.Fatal(err)
	}
	checkpoints, err := NewSQLiteCheckpoints(db, checkpointTable)
	if err != nil {
		t.Fatal(err)
	}
	failures, err := NewSQLiteFailures(db, failureTable)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if position, err := checkpoints.Load(ctx, "proj"); err != nil || position != 0 {
		t.Fatalf("initial position=%d err=%v", position, err)
	}
	if ok, err := checkpoints.Claim(ctx, "proj", "owner-a", time.Minute); err != nil || !ok {
		t.Fatalf("claim owner-a ok=%v err=%v", ok, err)
	}
	if ok, err := checkpoints.Claim(ctx, "proj", "owner-b", time.Minute); err != nil || ok {
		t.Fatalf("claim owner-b ok=%v err=%v", ok, err)
	}
	if err := checkpoints.Save(ctx, nil, "proj", 5, "owner-a"); err != nil {
		t.Fatal(err)
	}
	if err := checkpoints.Save(ctx, nil, "proj", 6, "owner-b"); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("wrong owner save err=%v", err)
	}
	if position, err := checkpoints.Load(ctx, "proj"); err != nil || position != 5 {
		t.Fatalf("position=%d err=%v", position, err)
	}
	if err := checkpoints.Rewind(ctx, "proj", 2); err != nil {
		t.Fatal(err)
	}
	if position, err := checkpoints.Load(ctx, "proj"); err != nil || position != 2 {
		t.Fatalf("rewound position=%d err=%v", position, err)
	}
	if err := failures.Record(ctx, nil, Failure{Projection: "proj", Position: 2, EventID: "event-2", Attempts: 1, Error: "boom"}); err != nil {
		t.Fatal(err)
	}
	list, err := failures.List(ctx, "proj", 10)
	if err != nil || len(list) != 1 || list[0].EventID != "event-2" {
		t.Fatalf("failures=%+v err=%v", list, err)
	}
	if err := failures.Clear(ctx, "proj", 2); err != nil {
		t.Fatal(err)
	}
	if list, err := failures.List(ctx, "proj", 10); err != nil || len(list) != 0 {
		t.Fatalf("cleared failures=%+v err=%v", list, err)
	}
}

const sqliteCheckpointDDL = `
CREATE TABLE IF NOT EXISTS ddd_projection_checkpoints (
    projection TEXT PRIMARY KEY,
    position INTEGER NOT NULL DEFAULT 0,
    lease_owner TEXT NOT NULL DEFAULT '',
    lease_until DATETIME NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

const sqliteFailureDDL = `
CREATE TABLE IF NOT EXISTS ddd_projection_failures (
    projection TEXT NOT NULL,
    position INTEGER NOT NULL,
    event_id TEXT NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    error TEXT NOT NULL,
    failed_at DATETIME NOT NULL,
    PRIMARY KEY (projection, position)
)`
