package infra_test

import (
	"context"
	"testing"
	"time"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/search"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/infra"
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

	const table = "ddd_tasks_it"
	if _, err := db.DB().Exec("DROP TABLE IF EXISTS " + table); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec("DROP TABLE IF EXISTS " + table + "_views"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec("DROP TABLE IF EXISTS " + table + "_outbox"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + table + ` (
		id VARCHAR(64) NOT NULL,
		title VARCHAR(128) NOT NULL DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT 'todo',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		deleted_at DATETIME NULL,
		version BIGINT NOT NULL DEFAULT 0,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + table + `_views (
		id VARCHAR(64) NOT NULL,
		title VARCHAR(128) NOT NULL DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT 'todo',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		version BIGINT NOT NULL DEFAULT 0,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec(`CREATE TABLE ` + table + `_outbox (
		id BIGINT NOT NULL AUTO_INCREMENT,
		event_name VARCHAR(128) NOT NULL,
		payload TEXT NOT NULL,
		occurred_at DATETIME NOT NULL,
		published_at DATETIME NULL,
		attempts INT NOT NULL DEFAULT 0,
		last_error TEXT NULL,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + table)
		_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + table + "_views")
		_, _ = db.DB().Exec("DROP TABLE IF EXISTS " + table + "_outbox")
	})

	repo, err := infra.NewRepositoryWithTable(db, table)
	if err != nil {
		t.Fatal(err)
	}
	task, err := domain.NewTask("repository task", "todo")
	if err != nil {
		t.Fatal(err)
	}
	projection, err := infra.NewTaskProjectionWithTable(db, table+"_views")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), task, projection, task.GetEvents()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.DB().Exec("DELETE FROM "+table+" WHERE id = ?", task.Id)
	})

	taskRepo, err := orm.New[infra.TaskRow](db, table)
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
	if err := repo.Update(context.Background(), task, projection, task.GetEvents()); err != nil {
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

	// 另一个状态的任务不应被 status=todo 命中
	other, err := domain.NewTask("done task", "done")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), other, projection, other.GetEvents()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.DB().Exec("DELETE FROM "+table+" WHERE id = ?", other.Id)
	})
	filtered, err := repo.Search(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if filtered.Total != 1 || len(filtered.Items) != 1 {
		t.Fatalf("条件过滤失败: total=%d items=%d", filtered.Total, len(filtered.Items))
	}

	// 字段投影 + 多列排序
	partial := query
	partial.Fields = []string{"id", "title"}
	partial.Order = []search.OrderBy{
		{Field: "status", Direction: "ASC"},
		{Field: "created_at", Direction: "DESC"},
	}
	partialResult, err := repo.Search(context.Background(), partial)
	if err != nil {
		t.Fatal(err)
	}
	if len(partialResult.Items) == 0 || partialResult.Items[0].Status != "" {
		t.Fatalf("字段投影未生效: %+v", partialResult.Items)
	}
	if partialResult.Items[0].Title == "" {
		t.Fatal("title 应被选中")
	}

	// Optimistic lock conflict
	first, err := repo.Find(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.Find(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	firstTitle := "first update"
	first.Update(&firstTitle, nil)
	if err := repo.Update(context.Background(), first, projection, first.GetEvents()); err != nil {
		t.Fatal(err)
	}
	secondTitle := "stale update"
	second.Update(&secondTitle, nil)
	if err := repo.Update(context.Background(), second, projection, second.GetEvents()); err == nil {
		t.Fatal("过期版本应冲突")
	} else if appErr, ok := core.AsAppError(err); !ok || appErr.Code != 40900 {
		t.Fatalf("err = %v", err)
	}

	// Delete
	if err := repo.Delete(context.Background(), task.Id, projection, task.GetEvents()); err != nil {
		t.Fatal(err)
	}
	if _, err := taskRepo.Find(context.Background(), task.Id); err == nil {
		t.Fatal("删除后仍能查到")
	}

	// Restore
	deleted, err := repo.FindDeleted(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if err := deleted.Restore(); err != nil {
		t.Fatal(err)
	}
	if err := repo.Restore(context.Background(), deleted, projection, deleted.GetEvents()); err != nil {
		t.Fatal(err)
	}
	restored, err := repo.Find(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Title != "first update" {
		t.Fatalf("restored = %+v", restored)
	}
}
