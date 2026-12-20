// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：orm_integration_test.go
// +----------------------------------------------------------------------

package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm"
)

type pgTask struct {
	orm.Model
	Uid    string `db:"uid"`
	Title  string `db:"title"`
	Amount int64  `db:"amount"`
}

func TestPostgresORMCRUD(t *testing.T) {
	dsn := os.Getenv("LIONGO_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LIONGO_POSTGRES_DSN is not set")
	}
	database, err := New(map[string]any{"dsn": dsn, "schema": "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.DB().Exec(`DROP TABLE IF EXISTS pg_orm_tasks`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.DB().Exec(`CREATE TABLE pg_orm_tasks (
		id BIGSERIAL PRIMARY KEY,
		uid VARCHAR(64) NOT NULL DEFAULT '',
		title VARCHAR(128) NOT NULL DEFAULT '',
		amount BIGINT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NULL,
		updated_at TIMESTAMPTZ NULL
	)`); err != nil {
		t.Fatal(err)
	}
	defer database.DB().Exec(`DROP TABLE IF EXISTS pg_orm_tasks`)

	repository, err := orm.New[pgTask](database, "pg_orm_tasks")
	if err != nil {
		t.Fatal(err)
	}
	task := &pgTask{Uid: "u1", Title: "hello", Amount: 10}
	if err := repository.Create(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if task.Id == 0 {
		t.Fatal("auto id was not written back")
	}
	found, err := repository.Find(context.Background(), task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if found == nil || found.Title != "hello" || found.Amount != 10 {
		t.Fatalf("found=%+v", found)
	}
	found.Title = "updated"
	if _, err := repository.Update(context.Background(), found); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.Delete(context.Background(), found.Id); err != nil {
		t.Fatal(err)
	}
}
