package infra_test

import (
	"context"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/ddd/search"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/infra"
	"github.com/darkerjoe/liongo/internal/x/envx"
	"github.com/darkerjoe/liongo/orm"
)

func TestRepositorySave(t *testing.T) {
	dsn := envx.String("LIONGO_MYSQL_DSN", "")
	if dsn == "" {
		t.Skip("set LIONGO_MYSQL_DSN to run integration test")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.DB().Exec(`CREATE TABLE IF NOT EXISTS ddd_tasks (
		id VARCHAR(64) NOT NULL,
		title VARCHAR(128) NOT NULL DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT 'todo',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}

	repo, err := infra.NewRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	task, err := domain.NewTask("repository task", "todo")
	if err != nil {
		t.Fatal(err)
	}
	projection := infra.NewTaskProjection()
	if err := repo.Save(context.Background(), task, projection); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.DB().Exec("DELETE FROM ddd_tasks WHERE id = ?", task.Id)
	})

	taskRepo, err := orm.New[infra.TaskRow](db, "ddd_tasks")
	if err != nil {
		t.Fatal(err)
	}
	row, err := taskRepo.Find(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if row.Title != "repository task" || row.Status != "todo" {
		t.Fatalf("row = %+v", row)
	}
	if row.CreatedAt.IsZero() {
		t.Fatal("created_at 未写入")
	}

	// Update
	task.Title = "updated repository task"
	task.UpdatedAt = task.CreatedAt.Add(time.Second)
	if err := repo.Update(context.Background(), task, projection); err != nil {
		t.Fatal(err)
	}
	row, err = taskRepo.Find(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if row.Title != "updated repository task" {
		t.Fatalf("updated row = %+v", row)
	}

	// Search
	query, err := search.NewBuilder().Build(search.Schema{
		"status": {Column: "status", Type: search.String, Ops: []string{"eq"}},
	}, search.Request{
		Where: []search.Filter{{Field: "status", Op: "eq", Value: "todo"}},
		Page:  1,
		Size:  10,
	})
	if err != nil {
		t.Fatal(err)
	}
	result, err := repo.Search(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if result.Total < 1 {
		t.Fatalf("search total = %d", result.Total)
	}

	// Delete
	if err := repo.Delete(context.Background(), task.Id); err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.Find(context.Background(), task.Id); err == nil {
		t.Fatal("删除后仍能查到")
	}
}
