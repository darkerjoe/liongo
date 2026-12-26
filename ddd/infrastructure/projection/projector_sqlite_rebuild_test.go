// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: SQLite projector rebuild integration test
// +----------------------------------------------------------------------
package projection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

type sqliteRebuildProjection struct{ readTable string }

func (p *sqliteRebuildProjection) Name() string { return "sqlite-rebuild" }

func (p *sqliteRebuildProjection) Apply(ctx context.Context, tx core.Db, record event.Record) error {
	var payload struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return err
	}
	exec, ok := sqlx.ExecutorFor(tx)
	if !ok {
		return fmt.Errorf("missing executor")
	}
	_, err := exec.ExecContext(ctx, `INSERT INTO "`+p.readTable+`" (id, value) VALUES (?, ?) ON CONFLICT (id) DO UPDATE SET value = excluded.value`, record.ID, payload.Value)
	return err
}

func (p *sqliteRebuildProjection) Clear(ctx context.Context, tx core.Db) error {
	exec, ok := sqlx.ExecutorFor(tx)
	if !ok {
		return fmt.Errorf("missing executor")
	}
	_, err := exec.ExecContext(ctx, `DELETE FROM "`+p.readTable+`"`)
	return err
}

func TestSQLiteProjectorRebuild(t *testing.T) {
	db, err := sqlite.New(map[string]any{"dsn": filepath.Join(t.TempDir(), "rebuild.db")})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	readTable := "ddd_rebuild_read"
	for _, statement := range []string{
		`CREATE TABLE ddd_event_stream (position INTEGER PRIMARY KEY AUTOINCREMENT, event_id TEXT NOT NULL UNIQUE, stream TEXT NOT NULL, stream_version INTEGER NOT NULL, root_id TEXT NOT NULL, root_type TEXT NOT NULL, root_version INTEGER NOT NULL DEFAULT 0, event_type TEXT NOT NULL, schema_version INTEGER NOT NULL DEFAULT 1, payload TEXT NOT NULL, metadata TEXT NULL, occurred_at DATETIME NOT NULL, created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, UNIQUE (stream, stream_version))`,
		`CREATE TABLE ddd_projection_checkpoints (projection TEXT PRIMARY KEY, position INTEGER NOT NULL DEFAULT 0, lease_owner TEXT NOT NULL DEFAULT '', lease_until DATETIME NULL, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE ` + readTable + ` (id TEXT PRIMARY KEY, value TEXT NOT NULL)`,
	} {
		if _, err := db.DB().Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	store, err := eventstore.NewSQLite(db, "ddd_event_stream")
	if err != nil {
		t.Fatal(err)
	}
	checkpoints, err := projection.NewSQLiteCheckpoints(db, "ddd_projection_checkpoints")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := store.Append(ctx, nil, "root:task:task-1", 0, []event.Envelope{
		sqliteRebuildEnvelope(t, "one"), sqliteRebuildEnvelope(t, "two"),
	}); err != nil {
		t.Fatal(err)
	}
	projectionState := &sqliteRebuildProjection{readTable: readTable}
	projector, err := projection.NewProjector(projection.Options{
		Store: store, Projection: projectionState, Checkpoints: checkpoints, DB: db,
		BatchSize: 10, MaxAttempts: 1, Backoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if processed, err := projector.RunOnce(ctx); err != nil || processed != 2 {
		t.Fatalf("processed=%d err=%v", processed, err)
	}
	if err := projector.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	if position, _ := checkpoints.Load(ctx, projectionState.Name()); position != 0 {
		t.Fatalf("checkpoint after rebuild=%d, want 0", position)
	}
	var count int
	if err := db.DB().QueryRow(`SELECT COUNT(*) FROM "` + readTable + `"`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("read model count=%d err=%v", count, err)
	}
	if processed, err := projector.RunOnce(ctx); err != nil || processed != 2 {
		t.Fatalf("replay processed=%d err=%v", processed, err)
	}
	if err := db.DB().QueryRow(`SELECT COUNT(*) FROM "` + readTable + `"`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("replayed read model count=%d err=%v", count, err)
	}
}

func sqliteRebuildEnvelope(t *testing.T, value string) event.Envelope {
	t.Helper()
	id, err := event.NewEventID()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{"value": value})
	if err != nil {
		t.Fatal(err)
	}
	return event.Envelope{
		ID: id, Type: "task.created", SchemaVersion: 1,
		RootID: "task-1", RootType: "task", RootVersion: 1,
		OccurredAt: time.Now().UTC(), Payload: payload,
	}
}
