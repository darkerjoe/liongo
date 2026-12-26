// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQL Server event stream integration tests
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
	"github.com/darkerjoe/liongo/internal/db/sqlserver"
)

func TestSQLServerStoreAppendReadAndRollback(t *testing.T) {
	dsn := os.Getenv("LIONGO_SQLSERVER_DSN")
	if dsn == "" {
		t.Skip("LIONGO_SQLSERVER_DSN is not set")
	}
	db, err := sqlserver.New(map[string]any{"dsn": dsn, "schema": "dbo"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	table := fmt.Sprintf("ddd_event_stream_ss_%d", time.Now().UnixNano())
	if _, err := db.DB().Exec(strings.ReplaceAll(sqlserverEventStreamDDL, "ddd_event_stream", table)); err != nil {
		t.Fatal(err)
	}
	defer db.DB().Exec("DROP TABLE IF EXISTS [" + table + "]")

	store, err := eventstore.NewSQLServer(db, table)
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
	err = db.Transaction(func(tx core.Db) error {
		if _, err := store.Append(ctx, tx, "root:task:rollback", 0, []event.Envelope{mysqlEnvelope(mysqlEventID(t))}); err != nil {
			return err
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("transaction error=%v", err)
	}
	rolledBack, err := store.ReadStream(ctx, "root:task:rollback", 0, 10)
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

const sqlserverEventStreamDDL = `
CREATE TABLE ddd_event_stream (
    position BIGINT IDENTITY(1,1) NOT NULL PRIMARY KEY,
    event_id VARCHAR(36) NOT NULL,
    stream NVARCHAR(255) NOT NULL,
    stream_version BIGINT NOT NULL,
    root_id NVARCHAR(128) NOT NULL,
    root_type NVARCHAR(128) NOT NULL,
    root_version BIGINT NOT NULL DEFAULT 0,
    event_type NVARCHAR(255) NOT NULL,
    schema_version INT NOT NULL DEFAULT 1,
    payload NVARCHAR(MAX) NOT NULL,
    metadata NVARCHAR(MAX) NULL,
    occurred_at DATETIME2(6) NOT NULL,
    created_at DATETIME2(6) NOT NULL DEFAULT SYSUTCDATETIME(),
    CONSTRAINT uk_ddd_event_stream_event_id UNIQUE (event_id),
    CONSTRAINT uk_ddd_event_stream_stream_version UNIQUE (stream, stream_version)
)`
