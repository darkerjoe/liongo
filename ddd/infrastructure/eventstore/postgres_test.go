// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: PostgreSQL event stream integration tests
// +----------------------------------------------------------------------
package eventstore_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/internal/db/postgres"
)

func TestPostgresStoreAppendReadAndRollback(t *testing.T) {
	dsn := os.Getenv("LIONGO_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LIONGO_POSTGRES_DSN is not set")
	}
	db, err := postgres.New(map[string]any{"dsn": dsn, "schema": "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	table := fmt.Sprintf("ddd_event_stream_pg_%d", time.Now().UnixNano())
	if _, err := db.DB().Exec(strings.ReplaceAll(postgresEventStreamDDL, "ddd_event_stream", table)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec("DROP TABLE IF EXISTS " + table)

	store, err := eventstore.NewPostgres(db, table)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	stream := "root:task:task-1"
	records, err := store.Append(ctx, nil, stream, 0, []event.Envelope{
		mysqlEnvelope(mysqlEventID(t)), mysqlEnvelope(mysqlEventID(t)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Position == 0 || records[1].StreamVersion != 2 {
		t.Fatalf("records=%+v", records)
	}
	read, err := store.Read(ctx, 0, 10)
	if err != nil || len(read) != 2 {
		t.Fatalf("read=%+v err=%v", read, err)
	}
	var payload struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(read[0].Payload, &payload); err != nil || payload.ID != "task-1" || read[0].Metadata["trace_id"] != "trace-1" {
		t.Fatalf("decoded event=%+v", read[0])
	}

	rollbackErr := errors.New("rollback")
	rollbackStream := "root:task:rollback"
	err = db.Transaction(func(tx core.Db) error {
		if _, err := store.Append(ctx, tx, rollbackStream, 0, []event.Envelope{mysqlEnvelope(mysqlEventID(t))}); err != nil {
			return err
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("transaction error=%v", err)
	}
	rolledBack, err := store.ReadStream(ctx, rollbackStream, 0, 10)
	if err != nil || len(rolledBack) != 0 {
		t.Fatalf("rollback stream=%+v err=%v", rolledBack, err)
	}

	if _, err := store.Append(ctx, nil, stream, 2, []event.Envelope{mysqlEnvelope(mysqlEventID(t))}); err != nil {
		t.Fatalf("append expected current version: %v", err)
	}
	if _, err := store.Append(ctx, nil, stream, 2, []event.Envelope{mysqlEnvelope(mysqlEventID(t))}); !errors.Is(err, eventstore.ErrVersionConflict) {
		t.Fatalf("version conflict error=%v", err)
	}
	if _, err := store.Append(ctx, nil, "root:task:task-2", 0, []event.Envelope{mysqlEnvelope(records[0].ID)}); !errors.Is(err, eventstore.ErrDuplicateEvent) {
		t.Fatalf("duplicate id error=%v", err)
	}
}

const postgresEventStreamDDL = `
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
