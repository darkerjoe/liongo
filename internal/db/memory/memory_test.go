// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Memory DB driver tests
// +----------------------------------------------------------------------
package memory

import "testing"

func TestMemoryDBIsolatedAndQueryable(t *testing.T) {
	first, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if _, err := first.DB().Exec(`CREATE TABLE tasks (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := first.DB().Exec(`INSERT INTO tasks (title) VALUES ('first')`); err != nil {
		t.Fatal(err)
	}
	var title string
	if err := first.DB().QueryRow(`SELECT title FROM tasks WHERE id = 1`).Scan(&title); err != nil || title != "first" {
		t.Fatalf("title=%q err=%v", title, err)
	}
	if _, err := second.DB().Exec(`SELECT title FROM tasks`); err == nil {
		t.Fatal("memory instances must be isolated")
	}
}
