// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：query_or_test.go
// +----------------------------------------------------------------------

package orm_test

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm"
)

func TestORGroupsAndSubquery(t *testing.T) {
	repo := newRepo(t)
	ctx := context.Background()

	items := []Task{
		{Uid: "o1", Title: "todo", Status: "todo", Amount: 10},
		{Uid: "o2", Title: "done", Status: "done", Amount: 20},
		{Uid: "o3", Title: "other", Status: "other", Amount: 30},
		{Uid: "o4", Title: "done-low", Status: "done", Amount: 5},
	}
	for i := range items {
		if err := repo.Create(ctx, &items[i]); err != nil {
			t.Fatal(err)
		}
	}

	// status=todo OR status=done
	list, err := repo.Query().Where("status", "todo").OrWhere("status", "done").Order("id", "ASC").All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("OR 结果 = %d, want 3", len(list))
	}

	// status=todo OR (status=done AND amount>=10)
	list, err = repo.Query().
		Where("status", "todo").
		OrWhere("status", "done").
		WhereOp("amount", "gte", 10).
		Order("id", "ASC").
		All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("分组结果 = %d, want 2: %+v", len(list), list)
	}

	// 子查询: id IN (SELECT ...)
	list, err = repo.Query().
		WhereInRaw("id", "SELECT id FROM orm_tasks WHERE status = ?", "done").
		Order("id", "ASC").
		All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("子查询结果 = %d, want 2", len(list))
	}

	// OR + 子查询
	list, err = repo.Query().
		Where("status", "todo").
		OrWhereInRaw("id", "SELECT id FROM orm_tasks WHERE status = ?", "other").
		Order("id", "ASC").
		All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("OR 子查询结果 = %d, want 2", len(list))
	}

	if _, err := repo.Query().WhereInRaw("id", "DELETE FROM orm_tasks").All(ctx); err == nil {
		t.Fatal("非 SELECT 子查询应报错")
	}
}

func TestORWithSoftDelete(t *testing.T) {
	truncate(t, "orm_soft_items")
	repo, err := orm.New[SoftItem](testDB, "orm_soft_items")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	first := &SoftItem{Name: "a"}
	second := &SoftItem{Name: "b"}
	if err := repo.Create(ctx, first); err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, second); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Delete(ctx, second.Id); err != nil {
		t.Fatal(err)
	}

	total, err := repo.Query().Where("name", "a").OrWhere("name", "b").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("软删除 + OR Count = %d, want 1", total)
	}
	unscoped, err := repo.Query().Unscoped().Where("name", "a").OrWhere("name", "b").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if unscoped != 2 {
		t.Fatalf("Unscoped + OR Count = %d, want 2", unscoped)
	}
}
