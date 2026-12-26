// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Complete DDD task reference example
// +----------------------------------------------------------------------
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/domain/model"
	"github.com/darkerjoe/liongo/ddd/infrastructure/eventstore"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/ddd/infrastructure/repository"
	"github.com/darkerjoe/liongo/internal/db/sqlite"
	"github.com/darkerjoe/liongo/internal/x/sqlx"
)

type taskCreated struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (taskCreated) GetName() string          { return "TaskCreated" }
func (taskCreated) GetDesc() string          { return "task created" }
func (e taskCreated) GetAttr() any           { return e }
func (taskCreated) GetOccurredOn() time.Time { return time.Now() }

type taskRenamed struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func (taskRenamed) GetName() string          { return "TaskRenamed" }
func (taskRenamed) GetDesc() string          { return "task renamed" }
func (e taskRenamed) GetAttr() any           { return e }
func (taskRenamed) GetOccurredOn() time.Time { return time.Now() }

type Task struct {
	model.EntityBase
}

func newTask(title string) *Task {
	task := &Task{}
	task.Initialize(map[string]any{"title": title, "version": 0})
	id, ok := task.NewEntityId()
	if !ok {
		panic("cannot allocate entity id")
	}
	task.EntityAttr["id"] = id.GetId()
	if err := task.RecordEvent(task, taskCreated{ID: id.GetId(), Title: title}); err != nil {
		panic(err)
	}
	return task
}

func (t *Task) ApplyTaskCreated(ev event.Event) {
	payload, ok := ev.GetAttr().(taskCreated)
	if !ok {
		return
	}
	t.EntityAttr["title"] = payload.Title
}

func (t *Task) ApplyTaskRenamed(ev event.Event) {
	payload, ok := ev.GetAttr().(taskRenamed)
	if !ok {
		return
	}
	t.EntityAttr["title"] = payload.Title
}

func (t *Task) Rename(title string) error {
	if err := t.RecordEvent(t, taskRenamed{ID: t.EntityAttr["id"].(string), Title: title}); err != nil {
		return err
	}
	return nil
}

func loadTask(db core.Db, id string) (*Task, error) {
	row, err := db.Table("ddd_task").Field("id,title,version").Where(map[string]any{"id": id}).Find()
	if err != nil {
		return nil, err
	}
	var gotID, title string
	var version int64
	if err := row.Scan(&gotID, &title, &version); err != nil {
		return nil, err
	}
	task := &Task{}
	task.Initialize(map[string]any{"id": gotID, "title": title, "version": version})
	task.SetVersion(version)
	if _, ok := task.InsEntityId(gotID); !ok {
		return nil, fmt.Errorf("invalid task id %q", gotID)
	}
	return task, nil
}

type TaskView struct{}

func (TaskView) Name() string { return "task-view" }
func (TaskView) Apply(_ context.Context, tx core.Db, record event.Record) error {
	var payload struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return err
	}
	if payload.ID == "" {
		payload.ID = record.RootID
	}
	exec, ok := sqlx.ExecutorFor(tx)
	if !ok {
		return fmt.Errorf("task view: transaction does not support SQL execution")
	}
	_, err := exec.ExecContext(context.Background(),
		`INSERT INTO ddd_task_view (id, title) VALUES (?, ?)
		 ON CONFLICT (id) DO UPDATE SET title = excluded.title`,
		payload.ID, payload.Title)
	return err
}

func openDB(dsn string) (core.Db, error) {
	db, err := sqlite.New(map[string]any{"dsn": dsn})
	if err != nil {
		return nil, err
	}
	for _, statement := range schemaSQL {
		if _, err := db.DB().Exec(statement); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func newProject(dsn string) (core.Db, *repository.RepositoryFactory, *projection.Projector, error) {
	db, err := openDB(dsn)
	if err != nil {
		return nil, nil, nil, err
	}
	store, err := eventstore.NewSQLite(db, "ddd_event_stream")
	if err != nil {
		db.Close()
		return nil, nil, nil, err
	}
	checkpoints, err := projection.NewSQLiteCheckpoints(db, "ddd_projection_checkpoints")
	if err != nil {
		db.Close()
		return nil, nil, nil, err
	}
	failures, err := projection.NewSQLiteFailures(db, "ddd_projection_failures")
	if err != nil {
		db.Close()
		return nil, nil, nil, err
	}
	projector, err := projection.NewProjector(projection.Options{
		Store: store, Projection: TaskView{}, Checkpoints: checkpoints, Failures: failures,
		DB: db, BatchSize: 50, MaxAttempts: 3, Backoff: time.Millisecond,
	})
	if err != nil {
		db.Close()
		return nil, nil, nil, err
	}
	repository := &repository.RepositoryFactory{
		Db: db, Table: "ddd_task", Pid: "id", EventStore: store, Checkpoints: checkpoints,
	}
	return db, repository, projector, nil
}

func listTasks(db core.Db) error {
	rows, err := db.DB().Query(`SELECT id, title FROM ddd_task_view ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			return err
		}
		fmt.Printf("task id=%s title=%q\n", id, title)
	}
	return rows.Err()
}

func main() {
	dsn := flag.String("dsn", "ddd-task.db", "SQLite database file path")
	workerMode := flag.Bool("worker", false, "run as a standalone projection worker")
	addr := flag.String("addr", ":9090", "worker HTTP status address")
	flag.Parse()
	ctx := context.Background()
	db, repository, projector, err := newProject(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if *workerMode {
		worker, err := projection.NewWorker([]*projection.Projector{projector}, *addr)
		if err != nil {
			log.Fatal(err)
		}
		if err := worker.Run(ctx); err != nil {
			log.Fatal(err)
		}
		return
	}

	task := newTask("write production reference")
	if err := repository.Save(ctx, task); err != nil {
		log.Fatal(err)
	}
	id := task.GetEntityIdString()
	fmt.Printf("created task id=%s version=%d\n", id, task.GetVersion())
	if _, err := projector.RunOnce(ctx); err != nil {
		log.Fatal(err)
	}

	task, err = loadTask(db, id)
	if err != nil {
		log.Fatal(err)
	}
	if err := task.Rename("run production reference"); err != nil {
		log.Fatal(err)
	}
	if err := repository.Save(ctx, task); err != nil {
		log.Fatal(err)
	}
	if _, err := projector.RunOnce(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("renamed task id=%s version=%d\n", id, task.GetVersion())
	if err := listTasks(db); err != nil {
		log.Fatal(err)
	}
}

var schemaSQL = []string{
	`CREATE TABLE IF NOT EXISTS ddd_task (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		version INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE TABLE IF NOT EXISTS ddd_task_view (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS ddd_event_stream (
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
	)`,
	`CREATE TABLE IF NOT EXISTS ddd_projection_checkpoints (
		projection TEXT PRIMARY KEY,
		position INTEGER NOT NULL DEFAULT 0,
		lease_owner TEXT NOT NULL DEFAULT '',
		lease_until DATETIME NULL,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS ddd_projection_failures (
		projection TEXT NOT NULL,
		position INTEGER NOT NULL,
		event_id TEXT NOT NULL,
		attempts INTEGER NOT NULL DEFAULT 0,
		error TEXT NOT NULL,
		failed_at DATETIME NOT NULL,
		PRIMARY KEY (projection, position)
	)`,
}
