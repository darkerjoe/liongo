// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Repository unit tests against the in-process SQLite driver
// +----------------------------------------------------------------------
package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/domain/model"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/ddd/infrastructure/repository"
	"github.com/darkerjoe/liongo/internal/db/memory"
)

// repoTaskModel is a small EntityModel over the tasks table used by these
// tests. It scans only the columns declared by the SQLite fixture.
type repoTaskModel struct{}

func (repoTaskModel) TableName() string { return "tasks" }

func (repoTaskModel) BuildEntity() model.Entity { return &repoEntity{} }

func (repoTaskModel) ScanRow(row *sql.Row) (model.Entity, error) {
	var id, version int64
	var value string
	if err := row.Scan(&id, &value, &version); err != nil {
		return nil, err
	}
	entity := &repoEntity{}
	entity.Initialize(map[string]any{"id": id, "value": value, "version": version})
	return entity, nil
}

func (repoTaskModel) ScanRows(rows *sql.Rows) ([]model.Entity, error) {
	defer rows.Close()
	var entities []model.Entity
	for rows.Next() {
		var id, version int64
		var value string
		if err := rows.Scan(&id, &value, &version); err != nil {
			return nil, err
		}
		entity := &repoEntity{}
		entity.Initialize(map[string]any{"id": id, "value": value, "version": version})
		entities = append(entities, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entities, nil
}

// repoLegacyTaskModel scans a table without a version column, mirroring
// aggregates saved before the optimistic-version convention existed.
type repoLegacyTaskModel struct{}

func (repoLegacyTaskModel) TableName() string { return "legacy_tasks" }

func (repoLegacyTaskModel) BuildEntity() model.Entity { return &repoEntity{} }

func (repoLegacyTaskModel) ScanRow(row *sql.Row) (model.Entity, error) {
	var id int64
	var value string
	if err := row.Scan(&id, &value); err != nil {
		return nil, err
	}
	entity := &repoEntity{}
	entity.Initialize(map[string]any{"id": id, "value": value})
	return entity, nil
}

func (repoLegacyTaskModel) ScanRows(rows *sql.Rows) ([]model.Entity, error) {
	defer rows.Close()
	var entities []model.Entity
	for rows.Next() {
		var id int64
		var value string
		if err := rows.Scan(&id, &value); err != nil {
			return nil, err
		}
		entity := &repoEntity{}
		entity.Initialize(map[string]any{"id": id, "value": value})
		entities = append(entities, entity)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return entities, nil
}

type repoValueCondition struct {
	value string
}

func (repoValueCondition) BuildStrSql() string { return "value = ?" }

func (c repoValueCondition) BuildPreSql() ([]string, []any) {
	return []string{"value = ?"}, []any{c.value}
}

const repositorySQLiteEventDDL = `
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

const repositorySQLiteCheckpointDDL = `
CREATE TABLE ddd_projection_checkpoints (
    projection TEXT PRIMARY KEY,
    position INTEGER NOT NULL DEFAULT 0,
    lease_owner TEXT NOT NULL DEFAULT '',
    lease_until DATETIME NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

func newRepositoryFixture(t *testing.T) (model.EntityModel, *repository.RepositoryFactory, core.Db) {
	t.Helper()
	db, err := memory.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.DB().Exec(`CREATE TABLE tasks (id INTEGER PRIMARY KEY, value TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE tasks_read (id INTEGER PRIMARY KEY AUTOINCREMENT, value TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	return repoTaskModel{}, repository.NewRepositoryFactory(db, "tasks"), db
}

func valueOf(t *testing.T, entity model.Entity) string {
	t.Helper()
	value, ok := entity.GetEntityAttr()["value"].(string)
	if !ok {
		t.Fatalf("value attribute is not a string: %#v", entity.GetEntityAttr())
	}
	return value
}

func TestRepositorySQLiteLegacyCRUD(t *testing.T) {
	_, _, db := newRepositoryFixture(t)
	if _, err := db.DB().Exec(`CREATE TABLE legacy_tasks (id INTEGER PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	em := repoLegacyTaskModel{}
	repo := repository.NewRepositoryFactory(db, "legacy_tasks")

	// Legacy save without a primary key inserts a new row; the database
	// assigns the id, so read it back before exercising the update path.
	entity := &repoEntity{}
	entity.Initialize(map[string]any{"value": "alpha"})
	if err := repo.Save(context.Background(), entity); err != nil {
		t.Fatal(err)
	}
	loaded, err := repo.ById("1", em)
	if err != nil {
		t.Fatal(err)
	}
	if got := valueOf(t, loaded); got != "alpha" {
		t.Fatalf("value=%q, want alpha", got)
	}
	loaded.GetEntityAttr()["value"] = "beta"
	if err := repo.Save(context.Background(), loaded); err != nil {
		t.Fatal(err)
	}
	loaded, err = repo.ById("1", em)
	if err != nil {
		t.Fatal(err)
	}
	if got := valueOf(t, loaded); got != "beta" {
		t.Fatalf("value=%q, want beta", got)
	}
	if got := loaded.GetVersion(); got != 0 {
		t.Fatalf("legacy entity version=%d, want 0", got)
	}

	rows, err := repo.Search([]core.DbCondition{repoValueCondition{"beta"}}, em)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || valueOf(t, rows[0]) != "beta" {
		t.Fatalf("search returned %d rows", len(rows))
	}
	if _, err := repo.ById("404", em); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing row error=%v", err)
	}
	if pid := repo.NextPid(); pid != 2 {
		t.Fatalf("next pid=%d, want 2", pid)
	}
	if uid := repo.NextUid(); uid == "" {
		t.Fatal("next uid is empty")
	}

	empty, err := memory.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	if pid := repository.NewRepositoryFactory(empty, "").NextPid(); pid != 0 {
		t.Fatalf("empty table next pid=%d, want 0", pid)
	}
}

func TestRepositorySQLiteVersioning(t *testing.T) {
	em, repo, db := newRepositoryFixture(t)

	entity := &repoEntity{}
	entity.Initialize(map[string]any{"id": 2, "value": "first", "version": int64(0)})
	if err := repo.Save(context.Background(), entity); err != nil {
		t.Fatal(err)
	}
	if entity.GetVersion() != 1 {
		t.Fatalf("version=%d, want 1", entity.GetVersion())
	}
	if got := entity.GetEntityAttr()["version"]; got != int64(1) {
		t.Fatalf("stored version attribute=%#v, want int64(1)", got)
	}

	entity.GetEntityAttr()["value"] = "second"
	if err := repo.Save(context.Background(), entity); err != nil {
		t.Fatal(err)
	}
	if entity.GetVersion() != 2 {
		t.Fatalf("version=%d, want 2", entity.GetVersion())
	}

	loaded, err := repo.ById("2", em)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.GetVersion() != 2 || valueOf(t, loaded) != "second" {
		t.Fatalf("loaded version=%d value=%q", loaded.GetVersion(), valueOf(t, loaded))
	}
	rows, err := repo.Search(nil, em)
	if err != nil || len(rows) != 1 || rows[0].GetVersion() != 2 {
		t.Fatalf("search rows=%d err=%v", len(rows), err)
	}

	stale := &repoEntity{}
	stale.Initialize(map[string]any{"id": 2, "value": "stale", "version": int64(1)})
	if err := repo.Save(context.Background(), stale); !errors.Is(err, repository.ErrVersionConflict) {
		t.Fatalf("stale save error=%v", err)
	}
	if stale.GetVersion() != 0 {
		t.Fatalf("stale entity version changed to %d", stale.GetVersion())
	}
	var version int64
	if err := db.DB().QueryRow(`SELECT version FROM tasks WHERE id = 2`).Scan(&version); err != nil || version != 2 {
		t.Fatalf("persisted version=%d err=%v", version, err)
	}

	mismatch := &repoEntity{}
	mismatch.Initialize(map[string]any{"id": 2, "value": "x", "version": int64(1)})
	mismatch.SetVersion(7)
	if err := repo.Save(context.Background(), mismatch); err == nil || !strings.Contains(err.Error(), "does not match version attribute") {
		t.Fatalf("version mismatch error=%v", err)
	}

	var zeroVersion int64
	if err := db.DB().QueryRow(`SELECT version FROM tasks WHERE id = 2`).Scan(&zeroVersion); err != nil || zeroVersion != 2 {
		t.Fatalf("version changed after rejected save: %d err=%v", zeroVersion, err)
	}
}

func TestRepositorySQLiteValidation(t *testing.T) {
	_, repo, _ := newRepositoryFixture(t)
	repo.EventStore = failingStore{err: errors.New("event store must not be reached")}
	ctx := context.Background()

	cases := []struct {
		name   string
		repo   *repository.RepositoryFactory
		entity model.Entity
		want   string
	}{
		{name: "nil db", repo: repository.NewRepositoryFactory(nil, "tasks"), entity: &repoEntity{}, want: "db is nil"},
		{name: "empty table", repo: repository.NewRepositoryFactory(repo.Db, ""), entity: &repoEntity{}, want: "table is empty"},
		{name: "nil entity", repo: repo, entity: nil, want: "entity is nil"},
		{
			name: "empty attributes",
			repo: repo,
			entity: func() model.Entity {
				e := &repoEntity{}
				e.Initialize(nil)
				return e
			}(),
			want: "attributes are empty",
		},
		{
			name: "non numeric version",
			repo: repo,
			entity: func() model.Entity {
				e := &repoEntity{}
				e.Initialize(map[string]any{"id": 9, "value": "x", "version": "not-a-number"})
				return e
			}(),
			want: "version attribute must be numeric",
		},
		{
			name: "version attr required for existing aggregate",
			repo: repo,
			entity: func() model.Entity {
				e := &repoEntity{}
				e.Initialize(map[string]any{"id": 9, "value": "x"})
				e.SetVersion(3)
				return e
			}(),
			want: "version attribute is required",
		},
		{
			name: "event aggregate requires version",
			repo: repo,
			entity: func() model.Entity {
				e := &repoEntity{}
				e.Initialize(map[string]any{"id": 9, "value": "x"})
				if err := e.RecordEvent(e, repoEvent{Value: "x"}); err != nil {
					t.Fatal(err)
				}
				return e
			}(),
			want: "event-bearing aggregate requires a version attribute",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.repo.Save(ctx, tc.entity)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error=%v, want substring %q", err, tc.want)
			}
		})
	}

	bound, err := repo.ById("1", nil)
	if err == nil || !strings.Contains(err.Error(), "entity model is nil") {
		t.Fatalf("ById nil model: entity=%v err=%v", bound, err)
	}
	entities, err := repo.Search(nil, nil)
	if err == nil || !strings.Contains(err.Error(), "entity model is nil") {
		t.Fatalf("Search nil model: entities=%v err=%v", entities, err)
	}
	if _, err := repository.NewRepositoryFactory(nil, "tasks").ById("1", repoTaskModel{}); err == nil {
		t.Fatal("ById with nil db should fail")
	}
	if _, err := repository.NewRepositoryFactory(nil, "tasks").Search(nil, repoTaskModel{}); err == nil {
		t.Fatal("Search with nil db should fail")
	}
}

func newRepositoryEventFixture(t *testing.T) (model.EntityModel, *repository.RepositoryFactory, core.Db) {
	t.Helper()
	em, repo, db := newRepositoryFixture(t)
	if _, err := db.DB().Exec(repositorySQLiteEventDDL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(repositorySQLiteCheckpointDDL); err != nil {
		t.Fatal(err)
	}
	store, err := eventstore.NewSQLite(db, "ddd_event_stream")
	if err != nil {
		t.Fatal(err)
	}
	checkpoints, err := projection.NewSQLiteCheckpoints(db, "ddd_projection_checkpoints")
	if err != nil {
		t.Fatal(err)
	}
	repo.EventStore = store
	repo.Checkpoints = checkpoints
	return em, repo, db
}

func newEventEntity(t *testing.T, id int64, value string, version int64) (*repoEntity, string) {
	t.Helper()
	entity := &repoEntity{}
	entity.Initialize(map[string]any{"id": id, "value": value, "version": version})
	entityID, ok := entity.NewEntityId()
	if !ok {
		t.Fatal("failed to create entity id")
	}
	return entity, entityID.GetId()
}

func TestRepositorySQLiteEventRequirements(t *testing.T) {
	_, repo, _ := newRepositoryEventFixture(t)

	entity, _ := newEventEntity(t, 3, "x", 0)
	entity.RecordEvent(entity, repoEvent{Value: "x"})
	noStore := repository.NewRepositoryFactory(repo.Db, "tasks")
	if err := noStore.Save(context.Background(), entity); err == nil || !strings.Contains(err.Error(), "event store is nil") {
		t.Fatalf("missing event store error=%v", err)
	}

	noCheckpoints := repository.NewRepositoryFactory(repo.Db, "tasks")
	noCheckpoints.EventStore = repo.EventStore
	if err := noCheckpoints.Save(context.Background(), entity, &repoProjection{readTable: "tasks_read"}); err == nil || !strings.Contains(err.Error(), "checkpoint store is nil") {
		t.Fatalf("missing checkpoint store error=%v", err)
	}

	noRoot := &repoEntity{}
	noRoot.Initialize(map[string]any{"id": 4, "value": "x", "version": int64(0)})
	noRoot.RecordEvent(noRoot, repoEvent{Value: "x"})
	if err := repo.Save(context.Background(), noRoot); err == nil || !strings.Contains(err.Error(), "root id is empty") {
		t.Fatalf("missing root id error=%v", err)
	}
}

func TestRepositorySQLiteEventsAndSyncProjection(t *testing.T) {
	em, repo, db := newRepositoryEventFixture(t)
	ctx := context.Background()

	entity, rootID := newEventEntity(t, 10, "created", 0)
	if err := entity.RecordEvent(entity, repoEvent{Value: "created"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, entity, &repoProjection{readTable: "tasks_read"}); err != nil {
		t.Fatal(err)
	}
	if entity.GetVersion() != 1 || len(entity.GetEvents()) != 0 {
		t.Fatalf("version=%d events=%d", entity.GetVersion(), len(entity.GetEvents()))
	}
	records, err := repo.EventStore.ReadStream(ctx, event.StreamName("tasks", rootID), 0, 10)
	if err != nil || len(records) != 1 || records[0].RootVersion != 1 {
		t.Fatalf("records=%+v err=%v", records, err)
	}
	var projected string
	if err := db.DB().QueryRow(`SELECT value FROM tasks_read WHERE id = 1`).Scan(&projected); err != nil || projected != "created" {
		t.Fatalf("projected value=%q err=%v", projected, err)
	}
	var checkpoint int64
	if err := db.DB().QueryRow(`SELECT position FROM ddd_projection_checkpoints WHERE projection = 'repo-checkpoint'`).Scan(&checkpoint); err != nil || checkpoint != records[0].Position {
		t.Fatalf("checkpoint=%d err=%v", checkpoint, err)
	}

	entity.GetEntityAttr()["value"] = "updated"
	if err := entity.RecordEvent(entity, repoEvent{Value: "updated"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, entity, &repoProjection{readTable: "tasks_read"}); err != nil {
		t.Fatal(err)
	}
	if entity.GetVersion() != 2 {
		t.Fatalf("version=%d, want 2", entity.GetVersion())
	}
	records, err = repo.EventStore.ReadStream(ctx, event.StreamName("tasks", rootID), 0, 10)
	if err != nil || len(records) != 2 {
		t.Fatalf("records=%d err=%v", len(records), err)
	}
	if err := db.DB().QueryRow(`SELECT value FROM tasks_read WHERE id = 2`).Scan(&projected); err != nil || projected != "updated" {
		t.Fatalf("second projected value=%q err=%v", projected, err)
	}

	// A failing projection must roll back the aggregate, the event stream and
	// the checkpoint together.
	failed, failedRoot := newEventEntity(t, 11, "rolled-back", 0)
	failed.RecordEvent(failed, repoEvent{Value: "rolled-back"})
	if err := repo.Save(ctx, failed, &repoProjection{readTable: "tasks_read", fail: true}); err == nil {
		t.Fatal("expected projection failure")
	}
	if len(failed.GetEvents()) != 1 {
		t.Fatalf("failed entity events=%d, want 1", len(failed.GetEvents()))
	}
	var count int
	if err := db.DB().QueryRow(`SELECT COUNT(*) FROM tasks WHERE id = 11`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rolled back aggregate count=%d err=%v", count, err)
	}
	if records, err := repo.EventStore.ReadStream(ctx, event.StreamName("tasks", failedRoot), 0, 10); err != nil || len(records) != 0 {
		t.Fatalf("rolled back stream=%+v err=%v", records, err)
	}
	if err := db.DB().QueryRow(`SELECT position FROM ddd_projection_checkpoints WHERE projection = 'repo-checkpoint'`).Scan(&checkpoint); err != nil || checkpoint != records[1].Position {
		t.Fatalf("checkpoint moved after rollback: %d err=%v", checkpoint, err)
	}

	// Non-event saves ignore projections and keep the legacy insert-or-update path.
	legacy := &repoEntity{}
	legacy.Initialize(map[string]any{"value": "legacy"})
	if err := repo.Save(ctx, legacy, &repoProjection{readTable: "tasks_read"}); err != nil {
		t.Fatal(err)
	}
	if loaded, err := repo.ById("11", em); err != nil || valueOf(t, loaded) != "legacy" {
		t.Fatalf("legacy loaded=%v err=%v", loaded, err)
	}
}

func TestRepositorySQLiteEventProjectionValidation(t *testing.T) {
	_, repo, _ := newRepositoryEventFixture(t)
	ctx := context.Background()

	for _, tc := range []struct {
		name       string
		projection projection.Projection
		want       string
	}{
		{name: "nil projection", projection: nil, want: "projection is nil"},
		{name: "empty name", projection: &namedProjection{}, want: "projection name is empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entity, _ := newEventEntity(t, 20, "x", 0)
			entity.RecordEvent(entity, repoEvent{Value: "x"})
			err := repo.Save(ctx, entity, tc.projection)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error=%v, want %q", err, tc.want)
			}
		})
	}

	// Append failures propagate out of the transaction.
	entity, _ := newEventEntity(t, 21, "conflict", 0)
	entity.RecordEvent(entity, repoEvent{Value: "conflict"})
	repo.EventStore = failingStore{err: errors.New("append failed")}
	if err := repo.Save(ctx, entity); err == nil || !strings.Contains(err.Error(), "append failed") {
		t.Fatalf("append error=%v", err)
	}
}

type namedProjection struct{}

func (*namedProjection) Name() string { return "" }

func (*namedProjection) Apply(context.Context, core.Db, event.Record) error {
	return nil
}

type failingStore struct {
	err error
}

func (s failingStore) CurrentVersion(context.Context, string) (int64, error) { return 0, nil }

func (s failingStore) Append(context.Context, core.Db, string, int64, []event.Envelope) ([]event.Record, error) {
	return nil, s.err
}

func (s failingStore) Read(context.Context, int64, int) ([]event.Record, error) {
	return nil, s.err
}

func (s failingStore) ReadStream(context.Context, string, int64, int) ([]event.Record, error) {
	return nil, s.err
}

func TestRepositorySQLiteSaveInsideTransaction(t *testing.T) {
	_, repo, db := newRepositoryFixture(t)
	ctx := context.Background()
	if _, err := db.DB().Exec(repositorySQLiteEventDDL); err != nil {
		t.Fatal(err)
	}
	store, err := eventstore.NewSQLite(db, "ddd_event_stream")
	if err != nil {
		t.Fatal(err)
	}
	repo.EventStore = store

	entity, rootID := newEventEntity(t, 30, "inside-tx", 0)
	if err := entity.RecordEvent(entity, repoEvent{Value: "inside-tx"}); err != nil {
		t.Fatal(err)
	}
	err = db.Transaction(func(tx core.Db) error {
		repo.Db = tx
		return repo.Save(ctx, entity)
	})
	if err != nil {
		t.Fatal(err)
	}
	// Caller-owned transaction: the repository must not clear events or bump
	// the entity version because it did not own the commit boundary.
	if len(entity.GetEvents()) != 1 || entity.GetVersion() != 0 {
		t.Fatalf("events=%d version=%d", len(entity.GetEvents()), entity.GetVersion())
	}
	records, err := store.ReadStream(ctx, event.StreamName("tasks", rootID), 0, 10)
	if err != nil || len(records) != 1 {
		t.Fatalf("records=%+v err=%v", records, err)
	}
}

func TestRepositorySQLitePrimaryKeyRequiredForUpdate(t *testing.T) {
	_, repo, db := newRepositoryFixture(t)
	if _, err := db.DB().Exec(`INSERT INTO tasks (id, value, version) VALUES (1, 'seed', 1)`); err != nil {
		t.Fatal(err)
	}
	entity := &repoEntity{}
	entity.Initialize(map[string]any{"value": "missing-pk", "version": int64(1)})
	err := repo.Save(context.Background(), entity)
	if err == nil || !strings.Contains(err.Error(), "requires a primary key") {
		t.Fatalf("error=%v", err)
	}
}
