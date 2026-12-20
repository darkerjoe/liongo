// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：orm_test.go
// +----------------------------------------------------------------------

package orm_test

import (
	"context"
	"os"
	"sync"
	"testing"

	liongo "github.com/darkerjoe/liongo/v8"
	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/x/envx"
	"github.com/darkerjoe/liongo/v8/orm"
)

var testDB core.Db

func TestMain(m *testing.M) {
	dsn := envx.String("LIONGO_MYSQL_DSN", "")
	if dsn == "" {
		println("skip orm tests: set LIONGO_MYSQL_DSN")
		os.Exit(0)
	}

	ins, err := liongo.NewMysqlWithConf(&liongo.MysqlOpts{Type: "mysql", DSN: dsn})
	if err != nil {
		println("skip orm tests: " + err.Error())
		os.Exit(0)
	}
	testDB = ins

	_, err = testDB.DB().Exec(`CREATE TABLE IF NOT EXISTS orm_tasks (
		id BIGINT NOT NULL AUTO_INCREMENT,
		uid VARCHAR(64) NOT NULL DEFAULT '',
		title VARCHAR(128) NOT NULL DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT '',
		amount BIGINT NOT NULL DEFAULT 0,
		created_at DATETIME NULL,
		updated_at DATETIME NULL,
		PRIMARY KEY (id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	if err != nil {
		println("skip orm tests: " + err.Error())
		os.Exit(0)
	}

	for _, ddl := range []string{
		`CREATE TABLE IF NOT EXISTS orm_users (
			id BIGINT NOT NULL AUTO_INCREMENT,
			name VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_posts (
			id BIGINT NOT NULL AUTO_INCREMENT,
			user_id BIGINT NOT NULL DEFAULT 0,
			title VARCHAR(128) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_tags (
			id BIGINT NOT NULL AUTO_INCREMENT,
			name VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_post_tags (
			post_id BIGINT NOT NULL,
			tag_id BIGINT NOT NULL,
			PRIMARY KEY (post_id, tag_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_soft_items (
			id BIGINT NOT NULL AUTO_INCREMENT,
			name VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL, deleted_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_profiles (
			id BIGINT NOT NULL AUTO_INCREMENT,
			user_id BIGINT NOT NULL DEFAULT 0,
			bio VARCHAR(255) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_docs (
			id VARCHAR(36) NOT NULL,
			title VARCHAR(128) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_doc_items (
			id VARCHAR(36) NOT NULL,
			doc_id VARCHAR(36) NOT NULL DEFAULT '',
			name VARCHAR(128) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_soft_parents (
			id BIGINT NOT NULL AUTO_INCREMENT,
			name VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS orm_soft_children (
			id BIGINT NOT NULL AUTO_INCREMENT,
			parent_id BIGINT NOT NULL DEFAULT 0,
			name VARCHAR(64) NOT NULL DEFAULT '',
			created_at DATETIME NULL, updated_at DATETIME NULL, deleted_at DATETIME NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	} {
		if _, err := testDB.DB().Exec(ddl); err != nil {
			println("skip orm tests: " + err.Error())
			os.Exit(0)
		}
	}

	code := m.Run()
	for _, table := range []string{"orm_tasks", "orm_users", "orm_posts", "orm_tags", "orm_post_tags", "orm_soft_items", "orm_profiles", "orm_docs", "orm_doc_items", "orm_soft_parents", "orm_soft_children"} {
		_, _ = testDB.DB().Exec("DROP TABLE IF EXISTS " + table)
	}
	_ = testDB.Close()
	os.Exit(code)
}

// Task 测试模型
type Task struct {
	orm.Model
	Uid    string `db:"uid"`
	Title  string `db:"title"`
	Status string `db:"status"`
	Amount int64  `db:"amount"`
}

func newRepo(t *testing.T) *orm.Repository[Task] {
	t.Helper()
	if _, err := testDB.DB().Exec("TRUNCATE TABLE orm_tasks"); err != nil {
		t.Fatal(err)
	}
	repo, err := orm.New[Task](testDB, "orm_tasks")
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestCreateFindUpdateDelete(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	task := &Task{Uid: "u1", Title: "写文档", Status: "todo", Amount: 10}
	if err := repo.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	if task.Id == 0 {
		t.Fatal("自增主键未回写")
	}
	if task.CreatedAt.IsZero() || task.UpdatedAt.IsZero() {
		t.Fatal("时间戳未自动填充")
	}

	found, err := repo.Find(ctx, task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if found.Title != "写文档" || found.Amount != 10 {
		t.Fatalf("found = %+v", found)
	}

	task.Title = "写手册"
	affected, err := repo.Update(ctx, task)
	if err != nil {
		t.Fatal(err)
	}
	if affected != 1 {
		t.Fatalf("affected = %d", affected)
	}
	found, err = repo.Find(ctx, task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if found.Title != "写手册" {
		t.Fatalf("title = %q", found.Title)
	}

	affected, err = repo.Delete(ctx, task.Id)
	if err != nil {
		t.Fatal(err)
	}
	if affected != 1 {
		t.Fatalf("delete affected = %d", affected)
	}
	if _, err := repo.Find(ctx, task.Id); err != orm.ErrNotFound {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestQueryOrderWhereIn(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	for i, item := range []struct {
		title  string
		status string
		amount int64
	}{
		{"A", "todo", 10},
		{"B", "done", 20},
		{"C", "todo", 30},
	} {
		if err := repo.Create(ctx, &Task{
			Uid: "u" + string(rune('0'+i)), Title: item.title, Status: item.status, Amount: item.amount,
		}); err != nil {
			t.Fatal(err)
		}
	}

	list, err := repo.Query().
		Where("status", "todo").
		WhereOp("amount", "gte", 20).
		Order("id", "DESC").
		All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "C" {
		t.Fatalf("list = %+v", list)
	}

	list, err = repo.Query().WhereIn("title", "A", "B").Order("id", "ASC").All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("in list = %+v", list)
	}

	total, err := repo.Query().Where("status", "todo").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 {
		t.Fatalf("total = %d", total)
	}
}

func TestPaginationAndBatch(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	batch := []*Task{
		{Uid: "b1", Title: "1", Status: "todo", Amount: 1},
		{Uid: "b2", Title: "2", Status: "todo", Amount: 2},
		{Uid: "b3", Title: "3", Status: "todo", Amount: 3},
	}
	ids, err := repo.InsertBatch(ctx, batch)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 3 {
		t.Fatalf("ids = %v", ids)
	}

	page, err := repo.Query().Order("id", "ASC").Page(2, 2).Paginate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || page.Pages != 2 || len(page.List) != 1 || page.Page != 2 {
		t.Fatalf("page = %+v", page)
	}
}

func TestConcurrentCreate(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	errCh := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			task := &Task{Uid: "c", Title: "concurrent", Status: "todo", Amount: int64(index)}
			if err := repo.Create(ctx, task); err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	total, err := repo.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 20 {
		t.Fatalf("count = %d, want 20", total)
	}
}

func TestSaveAndErrors(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	task := &Task{Uid: "s1", Title: "save", Status: "todo"}
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	if task.Id == 0 {
		t.Fatal("Save 未回写主键")
	}
	task.Title = "save2"
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	found, err := repo.Find(ctx, task.Id)
	if err != nil || found.Title != "save2" {
		t.Fatalf("found = %+v, err = %v", found, err)
	}

	if _, err := repo.Query().Where("id", -1).First(ctx); err != orm.ErrNotFound {
		t.Fatalf("err = %v", err)
	}
	if _, err := repo.Query().Where("not_exist", 1).All(ctx); err == nil {
		t.Fatal("未知列应报错")
	}
	if _, err := repo.Query().Order("id", "SIDEWAYS").All(ctx); err == nil {
		t.Fatal("非法排序方向应报错")
	}
}
