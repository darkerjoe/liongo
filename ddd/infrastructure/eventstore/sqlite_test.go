// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQLite event stream integration tests
// +----------------------------------------------------------------------
package eventstore_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

func TestSQLiteStoreAppendReadAndRollback(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "events.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table := "ddd_event_stream_sqlite"
	if _, err := db.DB().Exec(strings.ReplaceAll(sqliteEventStreamDDL, "ddd_event_stream", table)); err != nil {
		t.Fatal(err)
	}
	store, err := eventstore.NewSQLite(db, table)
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

const sqliteEventStreamDDL = `
CREATE TABLE IF NOT EXISTS ddd_event_stream (
    position INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id TEXT NOT NULL UNIQUE,
    stream TEXT NOT NULL,
    stream_version INTEGER NOT NULL,
    root_id TEXT NOT NULL,
    root_type TEXT NOT NULL,
    root_version INTEGER NOT NULL DEFAULT 0,
    event_type TEXT NOT NULL,
    schema_version INTEGER NOT NULL DEFAULT 1,
    payload TEXT NOT NULL,
    metadata TEXT NULL,
    occurred_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (stream, stream_version)
)`
