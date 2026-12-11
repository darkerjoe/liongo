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

package postgres

import (
	"os"
	"testing"
)

func TestPostgresCRUD(t *testing.T) {
	dsn := os.Getenv("LIONGO_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LIONGO_POSTGRES_DSN is not set")
	}
	database, err := New(map[string]any{"dsn": dsn, "schema": "public"})
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.DB().Exec(`DROP TABLE IF EXISTS pg_demo_tasks`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.DB().Exec(`CREATE TABLE pg_demo_tasks (
		id BIGSERIAL PRIMARY KEY,
		tenant_id VARCHAR(64) NOT NULL,
		title VARCHAR(255) NOT NULL
	)`); err != nil {
		t.Fatal(err)
	}
	defer database.DB().Exec(`DROP TABLE IF EXISTS pg_demo_tasks`)

	result, err := database.Table("pg_demo_tasks").Insert(map[string]any{
		"tenant_id": "t1", "title": "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil || id == 0 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	row, err := database.Table("pg_demo_tasks").Field("id,title").Where(map[string]any{"id": id}).Find()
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
	ids, err := database.Table("pg_demo_tasks").Inserts([]map[string]any{
		{"tenant_id": "t1", "title": "batch1"},
		{"tenant_id": "t1", "title": "batch2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] == 0 || ids[1] == 0 {
		t.Fatalf("batch ids=%v", ids)
	}
}
