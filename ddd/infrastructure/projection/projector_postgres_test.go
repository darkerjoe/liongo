// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Projector PostgreSQL end-to-end test
// +----------------------------------------------------------------------
package projection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/internal/db/postgres"
)

func TestPostgresProjectorEndToEnd(t *testing.T) {
	dsn := os.Getenv("LIONGO_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LIONGO_POSTGRES_DSN is not set")
	}
	db, err := postgres.New(map[string]any{"dsn": dsn, "schema": "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	streamTable := "ddd_event_stream_pg_" + suffix
	readTable := "ddd_projection_read_pg_" + suffix
	checkpointTable := "ddd_projection_checkpoints_pg_" + suffix
	ddl := []string{
		strings.ReplaceAll(postgresProjectorStreamDDL, "ddd_event_stream", streamTable),
		strings.ReplaceAll(postgresProjectorCheckpointDDL, "ddd_projection_checkpoints", checkpointTable),
		"CREATE TABLE " + readTable + " (id BIGSERIAL PRIMARY KEY, value VARCHAR(64) NOT NULL)",
	}
	for _, statement := range ddl {
		if _, err := db.DB().Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for _, table := range []string{streamTable, readTable, checkpointTable} {
			_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + table)
		}
	}()

	stream, err := eventstore.NewPostgres(db, streamTable)
	if err != nil {
		t.Fatal(err)
	}
	checkpoints, err := projection.NewPostgresCheckpoints(db, checkpointTable)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	eventID, _ := event.NewEventID()
	payload, _ := json.Marshal(map[string]string{"value": "projected"})
	if _, err := stream.Append(ctx, nil, "root:task:task-1", 0, []event.Envelope{{
		ID: eventID, Type: "task.created", SchemaVersion: 1,
		RootID: "task-1", RootType: "task", RootVersion: 1,
		OccurredAt: time.Now().UTC(), Payload: payload,
	}}); err != nil {
		t.Fatal(err)
	}
	proj := &postgresProjection{readTable: readTable}
	projector, err := projection.NewProjector(projection.Options{
		Store: stream, Projection: proj, Checkpoints: checkpoints, DB: db,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	processed, err := projector.RunOnce(ctx)
	if err != nil || processed != 1 {
		t.Fatalf("processed=%d err=%v", processed, err)
	}
	var value string
	if err := db.DB().QueryRow(`SELECT value FROM "` + readTable + `" WHERE id = 1`).Scan(&value); err != nil || value != "projected" {
		t.Fatalf("value=%q err=%v", value, err)
	}
	if pos, _ := checkpoints.Load(ctx, proj.Name()); pos != 1 {
		t.Fatalf("checkpoint=%d, want 1", pos)
	}
}

type postgresProjection struct {
	readTable string
}

func (p *postgresProjection) Name() string { return "postgres-projection" }

func (p *postgresProjection) Apply(_ context.Context, tx core.Db, record event.Record) error {
	var payload struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return err
	}
	_, err := tx.Table(p.readTable).Insert(map[string]any{"value": payload.Value})
	return err
}

const postgresProjectorStreamDDL = `
CREATE TABLE IF NOT EXISTS ddd_event_stream (
    position BIGSERIAL PRIMARY KEY,
    event_id VARCHAR(36) NOT NULL,
    stream VARCHAR(255) NOT NULL,
    stream_version BIGINT NOT NULL,
    root_id VARCHAR(128) NOT NULL,
    root_type VARCHAR(128) NOT NULL,
    root_version BIGINT NOT NULL DEFAULT 0,
    event_type VARCHAR(255) NOT NULL,
    schema_version INT NOT NULL DEFAULT 1,
    payload JSONB NOT NULL,
    metadata JSONB NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uk_ddd_event_stream_event_id UNIQUE (event_id),
    CONSTRAINT uk_ddd_event_stream_stream_version UNIQUE (stream, stream_version)
)`

const postgresProjectorCheckpointDDL = `
CREATE TABLE IF NOT EXISTS ddd_projection_checkpoints (
    projection VARCHAR(255) PRIMARY KEY,
    position BIGINT NOT NULL DEFAULT 0,
    lease_owner VARCHAR(255) NOT NULL DEFAULT '',
    lease_until TIMESTAMPTZ NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`
