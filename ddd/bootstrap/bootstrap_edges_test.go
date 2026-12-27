// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: DDD bootstrap stack options and error path tests
// +----------------------------------------------------------------------
package bootstrap

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/infrastructure/projection"
	"github.com/darkerjoe/liongo/internal/db/memory"
)

type noDialectDB struct{ core.Db }

type bootstrapDialectDB struct {
	core.Db
	dialect string
}

func (d bootstrapDialectDB) DialectName() string { return d.dialect }

func TestBootstrapOptionsAndErrors(t *testing.T) {
	if _, err := NewStack(nil, Options{}); err == nil {
		t.Fatal("nil db should fail")
	}
	db, err := memory.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	stack, err := NewStack(db, Options{})
	if err != nil {
		t.Fatalf("sqlite stack error=%v", err)
	}
	if stack.EventStore == nil || stack.Checkpoints == nil || stack.Failures == nil {
		t.Fatalf("stack stores incomplete: %+v", stack)
	}
	if _, err := NewStack(noDialectDB{Db: db}, Options{}); err == nil {
		t.Fatal("unsupported dialect should fail")
	}
	if _, err := NewMemoryStack(Options{Schema: []string{"CREATE TABLE broken (id"}}); err == nil {
		t.Fatal("invalid schema should fail")
	}
	stack2, err := NewMemoryStack(Options{
		RepositoryTable: "tasks", Pid: "uid", Projection: testProjection{},
		Metrics: core.NoopMetrics{}, Tracer: core.NoopTracer{},
		FailurePolicy: projection.FailurePolicyContinue,
		Schema: []string{
			"CREATE TABLE tasks (uid TEXT PRIMARY KEY, title TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 0)",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stack2.Close()
	if stack2.Repository == nil || stack2.Repository.Pid != "uid" || stack2.Projector == nil {
		t.Fatalf("stack2 incomplete: %+v", stack2)
	}
	if err := stack2.Rebuild(context.Background()); !errors.Is(err, projection.ErrProjectionNotRebuildable) {
		t.Fatalf("rebuild error=%v", err)
	}
	if _, err := stack2.ReplayFailure(context.Background()); !errors.Is(err, projection.ErrNoFailure) {
		t.Fatalf("replay failure error=%v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := stack2.RunProjector(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("run projector error=%v", err)
	}
}

func TestBootstrapDialectStacks(t *testing.T) {
	db, err := memory.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, dialect := range []string{"mysql", "postgres", "sqlite", "sqlserver"} {
		wrapper := bootstrapDialectDB{Db: db, dialect: dialect}
		stack, err := NewStack(wrapper, Options{})
		if err != nil {
			t.Fatalf("%s stack error=%v", dialect, err)
		}
		if stack.EventStore == nil || stack.Checkpoints == nil || stack.Failures == nil {
			t.Fatalf("%s stack incomplete: %+v", dialect, stack)
		}
		for name, opts := range map[string]Options{
			"event":      {EventTable: "bad table"},
			"checkpoint": {CheckpointTable: "bad table"},
			"failure":    {FailureTable: "bad table"},
		} {
			if _, err := NewStack(wrapper, opts); err == nil {
				t.Fatalf("%s %s table validation should fail", dialect, name)
			}
		}
	}
}

func TestBootstrapStackNilGuards(t *testing.T) {
	var nilStack *Stack
	if err := nilStack.Rebuild(context.Background()); err == nil {
		t.Fatal("nil stack rebuild should fail")
	}
	if _, err := nilStack.ReplayFailure(context.Background()); err == nil {
		t.Fatal("nil stack replay should fail")
	}
	if err := nilStack.RunProjector(context.Background()); err == nil {
		t.Fatal("nil stack run should fail")
	}
	if err := nilStack.Close(); err != nil {
		t.Fatalf("nil stack close error=%v", err)
	}
	empty := &Stack{}
	if err := empty.Rebuild(context.Background()); err == nil {
		t.Fatal("stack without projector rebuild should fail")
	}
	if _, err := empty.ReplayFailure(context.Background()); err == nil {
		t.Fatal("stack without projector replay should fail")
	}
	if err := empty.RunProjector(context.Background()); err == nil {
		t.Fatal("stack without projector run should fail")
	}
	if err := empty.Close(); err != nil {
		t.Fatalf("empty stack close error=%v", err)
	}
}
