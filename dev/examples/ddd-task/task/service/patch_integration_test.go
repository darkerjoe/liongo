package service_test

import (
	"context"
	"testing"

	liongo "github.com/darkerjoe/liongo"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/infra"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
	"github.com/darkerjoe/liongo/internal/x/envx"
)

func TestPatchRollback(t *testing.T) {
	dsn := envx.String("LIONGO_MYSQL_DSN", "")
	if dsn == "" {
		t.Skip("set LIONGO_MYSQL_DSN to run integration test")
	}
	db, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const table = "ddd_tasks_patch_it"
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
	task, err := domain.NewTask("rollback task", "todo")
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
	_, _ = db.DB().Exec("DELETE FROM " + table + "_outbox")
	t.Cleanup(func() {
		_, _ = db.DB().Exec("DELETE FROM "+table+" WHERE id = ?", task.Id)
	})

	patch := service.NewPatch(repo, projection)

	// 第二个操作失败, 第一个操作必须回滚
	_, err = patch.Execute(context.Background(), ddd.Input{Params: map[string]any{
		"patch": `[
			{"op":"update","params":{"id":"` + task.Id + `","title":"should rollback"}},
			{"op":"delete","params":{"id":"not-exists"}}
		]`,
	}})
	if err == nil {
		t.Fatal("应返回错误")
	}
	current, err := repo.Find(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if current.Title != "rollback task" {
		t.Fatalf("事务未回滚, title = %q", current.Title)
	}
	var outboxCount int
	if err := db.DB().QueryRow("SELECT COUNT(*) FROM " + table + "_outbox").Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount != 0 {
		t.Fatalf("回滚时不应写入事件: %d", outboxCount)
	}

	// 成功提交后统一发布事件
	result, err := patch.Execute(context.Background(), ddd.Input{Params: map[string]any{
		"patch": `[
			{"op":"update","params":{"id":"` + task.Id + `","title":"committed"}},
			{"op":"delete","params":{"id":"` + task.Id + `"}}
		]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := result.([]dto.PatchResult); !ok {
		t.Fatalf("result = %#v", result)
	}
	if _, err := repo.Find(context.Background(), task.Id); err == nil {
		t.Fatal("软删除后不应查到")
	}
	if err := db.DB().QueryRow("SELECT COUNT(*) FROM " + table + "_outbox").Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount == 0 {
		t.Fatal("提交后应写入 outbox 事件")
	}
}
