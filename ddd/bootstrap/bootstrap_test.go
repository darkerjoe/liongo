// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Bootstrap memory stack tests
// +----------------------------------------------------------------------
package bootstrap

import (
	"context"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/domain/event"
	"github.com/darkerjoe/liongo/ddd/domain/model"
)

type testEvent struct{}

func (testEvent) GetName() string          { return "TaskCreated" }
func (testEvent) GetDesc() string          { return "task created" }
func (testEvent) GetAttr() any             { return nil }
func (testEvent) GetOccurredOn() time.Time { return time.Now() }

type testTask struct{ model.EntityBase }

func TestMemoryStack(t *testing.T) {
	stack, err := NewMemoryStack(Options{
		RepositoryTable: "test_tasks",
		Projection:      testProjection{},
		Schema: []string{
			`CREATE TABLE test_tasks (id TEXT PRIMARY KEY, title TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 0)`,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stack.Close()
	if stack.Repository == nil || stack.Projector == nil || stack.Commands == nil || stack.Queries == nil || stack.ReadModels == nil {
		t.Fatalf("incomplete stack: %+v", stack)
	}
	task := &testTask{}
	task.Initialize(map[string]any{"title": "test", "version": 0})
	id, ok := task.NewEntityId()
	if !ok {
		t.Fatal("cannot allocate entity id")
	}
	task.EntityAttr["id"] = id.GetId()
	if err := task.RecordEvent(task, testEvent{}); err != nil {
		t.Fatal(err)
	}
	if err := stack.Repository.Save(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if processed, err := stack.Projector.RunOnce(context.Background()); err != nil || processed != 1 {
		t.Fatalf("processed=%d err=%v", processed, err)
	}
}

type testProjection struct{}

func (testProjection) Name() string { return "bootstrap-projection" }
func (testProjection) Apply(context.Context, core.Db, event.Record) error {
	return nil
}
