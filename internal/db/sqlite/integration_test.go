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

package sqlite

import (
	"path/filepath"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm"
)

type sqliteTask struct {
	orm.Model
	Title string `db:"title"`
}

func TestSQLitePoolOptions(t *testing.T) {
	database, err := New(map[string]any{
		"dsn":                       filepath.Join(t.TempDir(), "pool.db"),
		"max_open_conns":            2,
		"max_idle_conns":            1,
		"conn_max_lifetime_seconds": 30,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if got := database.DB().Stats().MaxOpenConnections; got != 2 {
		t.Fatalf("max open = %d", got)
	}
}

func TestSQLiteCRUDAndORM(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "liongo.db")
	database, err := New(map[string]any{"dsn": dsn})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.DB().Exec(`CREATE TABLE app_tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL DEFAULT '',
		created_at DATETIME NULL,
		updated_at DATETIME NULL
	)`); err != nil {
		t.Fatal(err)
	}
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

	repository, err := orm.New[sqliteTask](database, "app_tasks")
	if err != nil {
		t.Fatal(err)
	}
	task := &sqliteTask{Title: "orm"}
	if err := repository.Create(nil, task); err != nil {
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
	large := make([]map[string]any, 1200)
	for i := range large {
		large[i] = map[string]any{"title": "large"}
	}
	ids, err = database.Table("app_tasks").Inserts(large)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != len(large) {
		t.Fatalf("large batch ids=%d", len(ids))
	}
}
