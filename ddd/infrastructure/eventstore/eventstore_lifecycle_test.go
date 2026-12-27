// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Event store validation, cancellation and SQLite lifecycle tests
// +----------------------------------------------------------------------
package eventstore

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
)

func TestEventStoreValidationHelpers(t *testing.T) {
	if normalizeContext(nil) == nil {
		t.Fatal("nil context should be normalized")
	}
	if err := validateRead(-1, 1); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("negative cursor error=%v", err)
	}
	if err := validateRead(0, 0); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("zero limit error=%v", err)
	}
	if err := validateRead(0, 1); err != nil {
		t.Fatalf("valid read error=%v", err)
	}
	if err := validateAppend("", 0, []event.Envelope{envelope("e1", 1)}); !errors.Is(err, ErrInvalidStream) {
		t.Fatalf("invalid stream error=%v", err)
	}
	if err := validateAppend("root:task:1", -1, []event.Envelope{envelope("e1", 1)}); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("negative version error=%v", err)
	}
	if err := validateAppend("root:task:1", 0, nil); !errors.Is(err, ErrInvalidBatch) {
		t.Fatalf("empty batch error=%v", err)
	}
	if err := validateAppend("root:task:1", 0, []event.Envelope{{}}); err == nil || !strings.Contains(err.Error(), "id is required") {
		t.Fatalf("invalid envelope error=%v", err)
	}
}

func TestMemoryPositionsAndCancellation(t *testing.T) {
	ctx := context.Background()
	store := NewMemory()
	if position, err := store.LatestPosition(ctx); err != nil || position != 0 {
		t.Fatalf("initial position=%d err=%v", position, err)
	}
	if _, err := store.Append(ctx, nil, "root:task:1", 0, []event.Envelope{envelope("e1", 1)}); err != nil {
		t.Fatal(err)
	}
	if position, err := store.LatestPosition(ctx); err != nil || position != 1 {
		t.Fatalf("position=%d err=%v", position, err)
	}
	if _, err := store.Read(ctx, 0, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, -1, 1); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("negative cursor error=%v", err)
	}
	if _, err := store.Read(ctx, 0, 0); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("zero limit error=%v", err)
	}
	if _, err := store.ReadStream(ctx, "bad stream!", 0, 1); !errors.Is(err, ErrInvalidStream) {
		t.Fatalf("invalid stream error=%v", err)
	}
	if _, err := store.ReadStream(ctx, "root:task:1", -1, 1); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("negative stream cursor error=%v", err)
	}
	if _, err := store.ReadStream(ctx, "root:task:1", 0, 0); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("zero stream limit error=%v", err)
	}
	if _, err := store.CurrentVersion(ctx, "bad stream!"); !errors.Is(err, ErrInvalidStream) {
		t.Fatalf("invalid stream version error=%v", err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.CurrentVersion(cancelled, "root:task:1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled CurrentVersion error=%v", err)
	}
	if _, err := store.LatestPosition(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled LatestPosition error=%v", err)
	}
	if _, err := store.Append(cancelled, nil, "root:task:1", 1, []event.Envelope{envelope("e2", 2)}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Append error=%v", err)
	}
	if _, err := store.Read(cancelled, 0, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Read error=%v", err)
	}
	if _, err := store.ReadStream(cancelled, "root:task:1", 0, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled ReadStream error=%v", err)
	}
}

const eventstoreSQLiteDDL = `
CREATE TABLE ddd_event_stream (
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

func TestSQLiteStoreLifecycle(t *testing.T) {
	if _, err := NewSQLite(nil, ""); err == nil {
		t.Fatal("nil db should fail")
	}
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "events.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.DB().Exec(eventstoreSQLiteDDL); err != nil {
		t.Fatal(err)
	}
	if _, err := NewSQLite(db, "bad-table!"); err == nil {
		t.Fatal("invalid table should fail")
	}
	// Empty table defaults to ddd_event_stream.
	store, err := NewSQLite(db, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if version, err := store.CurrentVersion(ctx, "root:task:1"); err != nil || version != 0 {
		t.Fatalf("initial version=%d err=%v", version, err)
	}
	if position, err := store.LatestPosition(ctx); err != nil || position != 0 {
		t.Fatalf("initial position=%d err=%v", position, err)
	}
	records, err := store.Append(ctx, nil, "root:task:1", 0, []event.Envelope{envelope("e1", 1), envelope("e2", 2)})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("records=%d", len(records))
	}
	if version, err := store.CurrentVersion(ctx, "root:task:1"); err != nil || version != 2 {
		t.Fatalf("version=%d err=%v", version, err)
	}
	if position, err := store.LatestPosition(ctx); err != nil || position != records[1].Position {
		t.Fatalf("position=%d err=%v", position, err)
	}
	if _, err := store.Read(ctx, 0, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(ctx, -1, 1); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("negative cursor error=%v", err)
	}
	if _, err := store.Read(ctx, 0, 0); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("zero limit error=%v", err)
	}
	if _, err := store.ReadStream(ctx, "bad stream!", 0, 1); !errors.Is(err, ErrInvalidStream) {
		t.Fatalf("invalid stream error=%v", err)
	}
	if _, err := store.ReadStream(ctx, "root:task:1", 0, 0); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("zero limit error=%v", err)
	}
	if _, err := store.CurrentVersion(ctx, "bad stream!"); !errors.Is(err, ErrInvalidStream) {
		t.Fatalf("invalid stream version error=%v", err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := store.CurrentVersion(cancelled, "root:task:1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled version error=%v", err)
	}
	if _, err := store.LatestPosition(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled position error=%v", err)
	}
	if _, err := store.Append(cancelled, nil, "root:task:1", 2, []event.Envelope{envelope("e3", 3)}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled append error=%v", err)
	}
	if _, err := store.Read(cancelled, 0, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled read error=%v", err)
	}
	if _, err := store.ReadStream(cancelled, "root:task:1", 0, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled read stream error=%v", err)
	}
}
