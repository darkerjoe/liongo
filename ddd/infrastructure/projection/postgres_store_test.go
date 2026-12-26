// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: PostgreSQL checkpoint and failure store tests
// +----------------------------------------------------------------------
package projection

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/internal/db/postgres"
)

func TestPostgresCheckpointsAndFailures(t *testing.T) {
	dsn := os.Getenv("LIONGO_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LIONGO_POSTGRES_DSN is not set")
	}
	db, err := postgres.New(map[string]any{"dsn": dsn, "schema": "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	suffix := time.Now().UnixNano()
	checkpointTable := fmt.Sprintf("ddd_projection_checkpoints_pg_%d", suffix)
	failureTable := fmt.Sprintf("ddd_projection_failures_pg_%d", suffix)
	if _, err := db.DB().Exec(strings.ReplaceAll(postgresCheckpointDDL, "ddd_projection_checkpoints", checkpointTable)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec("DROP TABLE IF EXISTS " + checkpointTable)
	if _, err := db.DB().Exec(strings.ReplaceAll(postgresFailureDDL, "ddd_projection_failures", failureTable)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec("DROP TABLE IF EXISTS " + failureTable)

	checkpoints, err := NewPostgresCheckpoints(db, checkpointTable)
	if err != nil {
		t.Fatal(err)
	}
	failures, err := NewPostgresFailures(db, failureTable)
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

const postgresCheckpointDDL = `
CREATE TABLE IF NOT EXISTS ddd_projection_checkpoints (
    projection VARCHAR(255) PRIMARY KEY,
    position BIGINT NOT NULL DEFAULT 0,
    lease_owner VARCHAR(255) NOT NULL DEFAULT '',
    lease_until TIMESTAMPTZ NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`

const postgresFailureDDL = `
CREATE TABLE IF NOT EXISTS ddd_projection_failures (
    projection VARCHAR(255) NOT NULL,
    position BIGINT NOT NULL,
    event_id VARCHAR(36) NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    error TEXT NOT NULL,
    failed_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (projection, position)
)`
