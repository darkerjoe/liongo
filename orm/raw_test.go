// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：raw_test.go
// +----------------------------------------------------------------------

package orm_test

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm"
)

func TestRawCTEAndUnion(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	for _, item := range []Task{
		{Uid: "r1", Title: "todo", Status: "todo", Amount: 1},
		{Uid: "r2", Title: "done", Status: "done", Amount: 2},
		{Uid: "r3", Title: "other", Status: "other", Amount: 3},
	} {
		task := item
		if err := repo.Create(ctx, &task); err != nil {
			t.Fatal(err)
		}
	}

	list, err := repo.Raw(ctx,
		"WITH todo AS (SELECT * FROM orm_tasks WHERE status = ?) SELECT * FROM todo ORDER BY id",
		"todo",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Status != "todo" {
		t.Fatalf("CTE = %+v", list)
	}

	list, err = repo.Raw(ctx,
		"SELECT * FROM orm_tasks WHERE status = ? UNION ALL SELECT * FROM orm_tasks WHERE status = ? ORDER BY id",
		"todo", "done",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("UNION = %d", len(list))
	}

	first, err := repo.RawOne(ctx, "SELECT * FROM orm_tasks WHERE status = ? ORDER BY id", "done")
	if err != nil {
		t.Fatal(err)
	}
	if first.Uid != "r2" {
		t.Fatalf("RawOne = %+v", first)
	}
	if _, err := repo.RawOne(ctx, "SELECT * FROM orm_tasks WHERE id = ?", -1); err != orm.ErrNotFound {
		t.Fatalf("err = %v", err)
	}
	if _, err := repo.Raw(ctx, "DELETE FROM orm_tasks"); err == nil {
		t.Fatal("非 SELECT/WITH 查询应报错")
	}
}

func TestCascadeBatchChildren(t *testing.T) {
	truncate(t, "orm_users", "orm_posts")
	ctx := context.Background()

	repo, err := orm.New[User](testDB, "orm_users")
	if err != nil {
		t.Fatal(err)
	}
	user := &User{Name: "batch-user", Posts: make([]Post, 0, 50)}
	for i := 0; i < 50; i++ {
		user.Posts = append(user.Posts, Post{Title: "batch"})
	}
	if err := repo.CreateCascade(ctx, user, "Posts"); err != nil {
		t.Fatal(err)
	}
	if len(user.Posts) != 50 || user.Posts[49].Id == 0 {
		t.Fatalf("批量子记录主键回写失败: %+v", user.Posts[49])
	}

	postRepo, err := orm.New[Post](testDB, "orm_posts")
	if err != nil {
		t.Fatal(err)
	}
	count, err := postRepo.Query().Where("user_id", user.Id).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 50 {
		t.Fatalf("posts = %d", count)
	}
}
