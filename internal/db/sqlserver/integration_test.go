// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：integration_test.go
// +----------------------------------------------------------------------

package sqlserver

import (
	"context"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm"
)

type sqlserverTask struct {
	orm.Model
	Title string `db:"title"`
}

func TestSQLServerCRUDAndORM(t *testing.T) {
	dsn := os.Getenv("LIONGO_SQLSERVER_DSN")
	if dsn == "" {
		t.Skip("LIONGO_SQLSERVER_DSN is not set")
	}
	database, err := New(map[string]any{"dsn": dsn, "schema": "dbo"})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	_, _ = database.DB().Exec("DROP TABLE IF EXISTS app_tasks")
	if _, err := database.DB().Exec(`CREATE TABLE app_tasks (
		id BIGINT IDENTITY(1,1) PRIMARY KEY,
		title VARCHAR(128) NOT NULL DEFAULT '',
		created_at DATETIME2 NULL,
		updated_at DATETIME2 NULL
	)`); err != nil {
		t.Fatal(err)
	}
	defer database.DB().Exec("DROP TABLE IF EXISTS app_tasks")

	result, err := database.Table("app_tasks").Insert(map[string]any{"title": "hello"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil || id == 0 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	row, err := database.Table("app_tasks").Field("id,title").Where(map[string]any{"id": id}).Find()
	if err != nil {
		t.Fatal(err)
	}
	var gotID int64
	var title string
	if err := row.Scan(&gotID, &title); err != nil {
		t.Fatal(err)
	}
	if gotID != id || title != "hello" {
		t.Fatalf("id=%d title=%q", gotID, title)
	}

	repository, err := orm.New[sqlserverTask](database, "app_tasks")
	if err != nil {
		t.Fatal(err)
	}
	task := &sqlserverTask{Title: "orm"}
	if err := repository.Create(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if task.Id == 0 {
		t.Fatal("orm id was not written back")
	}
	ids, err := database.Table("app_tasks").Inserts([]map[string]any{
		{"title": "batch1"},
		{"title": "batch2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] == 0 || ids[1] == 0 {
		t.Fatalf("batch ids=%v", ids)
	}
}
