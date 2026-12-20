// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：cascade_delete_test.go
// +----------------------------------------------------------------------

package orm_test

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/v8/orm"
)

func TestCreateCascadeStringPK(t *testing.T) {
	truncate(t, "orm_docs", "orm_doc_items")
	ctx := context.Background()

	docRepo, err := orm.New[Doc](testDB, "orm_docs")
	if err != nil {
		t.Fatal(err)
	}
	doc := &Doc{
		Id:    "doc-1",
		Title: "string pk",
		Items: []DocItem{
			{Id: "item-1", Name: "a"},
			{Id: "item-2", Name: "b"},
		},
	}
	if err := docRepo.CreateCascade(ctx, doc, "Items"); err != nil {
		t.Fatal(err)
	}

	loaded, err := docRepo.Query().With("Items").Where("id", "doc-1").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Items) != 2 {
		t.Fatalf("Items = %d", len(loaded.Items))
	}
	for _, item := range loaded.Items {
		if item.DocId != "doc-1" {
			t.Fatalf("DocId = %q", item.DocId)
		}
	}
}

func TestDeleteCascade(t *testing.T) {
	truncate(t, "orm_users", "orm_posts", "orm_tags", "orm_post_tags")
	ctx := context.Background()

	userRepo, err := orm.New[User](testDB, "orm_users")
	if err != nil {
		t.Fatal(err)
	}
	postRepo, err := orm.New[Post](testDB, "orm_posts")
	if err != nil {
		t.Fatal(err)
	}
	tagRepo, err := orm.New[Tag](testDB, "orm_tags")
	if err != nil {
		t.Fatal(err)
	}

	// hasMany: 删除用户及其文章
	user := &User{Name: "delete-user", Posts: []Post{{Title: "p1"}, {Title: "p2"}}}
	if err := userRepo.SaveCascade(ctx, user, "Posts"); err != nil {
		t.Fatal(err)
	}
	if err := userRepo.DeleteCascade(ctx, user.Id, "Posts"); err != nil {
		t.Fatal(err)
	}
	if _, err := userRepo.Find(ctx, user.Id); err != orm.ErrNotFound {
		t.Fatalf("user err = %v", err)
	}
	if count, err := postRepo.Query().Where("user_id", user.Id).Count(ctx); err != nil || count != 0 {
		t.Fatalf("posts = %d, err = %v", count, err)
	}

	// manyToMany: 只删关联, 不删标签
	post := &Post{Title: "tagged", Tags: []Tag{{Name: "keep-a"}, {Name: "keep-b"}}}
	if err := postRepo.SaveCascade(ctx, post, "Tags"); err != nil {
		t.Fatal(err)
	}
	if err := postRepo.DeleteCascade(ctx, post.Id, "Tags"); err != nil {
		t.Fatal(err)
	}
	if count, err := tagRepo.Query().Count(ctx); err != nil || count != 2 {
		t.Fatalf("tags = %d, err = %v", count, err)
	}
	var joins int
	if err := testDB.DB().QueryRow("SELECT COUNT(*) FROM orm_post_tags WHERE post_id = ?", post.Id).Scan(&joins); err != nil {
		t.Fatal(err)
	}
	if joins != 0 {
		t.Fatalf("joins = %d", joins)
	}

	// belongsTo 禁止级联删除
	other := &Post{Title: "belongs-to"}
	if err := postRepo.Create(ctx, other); err != nil {
		t.Fatal(err)
	}
	if err := postRepo.DeleteCascade(ctx, other.Id, "User"); err == nil {
		t.Fatal("belongsTo 应禁止级联删除")
	}
	if _, err := postRepo.Find(ctx, other.Id); err != nil {
		t.Fatalf("post 不应被删除: %v", err)
	}
}

func TestUnbind(t *testing.T) {
	truncate(t, "orm_users", "orm_posts", "orm_tags", "orm_post_tags")
	ctx := context.Background()

	userRepo, err := orm.New[User](testDB, "orm_users")
	if err != nil {
		t.Fatal(err)
	}
	postRepo, err := orm.New[Post](testDB, "orm_posts")
	if err != nil {
		t.Fatal(err)
	}
	tagRepo, err := orm.New[Tag](testDB, "orm_tags")
	if err != nil {
		t.Fatal(err)
	}

	// hasMany 解绑: 子记录保留, 外键置零
	user := &User{Name: "unbind-user", Posts: []Post{{Title: "p1"}, {Title: "p2"}}}
	if err := userRepo.SaveCascade(ctx, user, "Posts"); err != nil {
		t.Fatal(err)
	}
	if err := userRepo.Unbind(ctx, user.Id, "Posts"); err != nil {
		t.Fatal(err)
	}
	if _, err := userRepo.Find(ctx, user.Id); err != nil {
		t.Fatalf("user 不应被删除: %v", err)
	}
	posts, err := postRepo.Query().Where("user_id", 0).Count(ctx)
	if err != nil || posts != 2 {
		t.Fatalf("解绑 posts = %d, err = %v", posts, err)
	}

	// m2m 解绑: 关联表清空, 标签保留
	post := &Post{Title: "unbind-tags", Tags: []Tag{{Name: "u-a"}, {Name: "u-b"}}}
	if err := postRepo.SaveCascade(ctx, post, "Tags"); err != nil {
		t.Fatal(err)
	}
	if err := postRepo.Unbind(ctx, post.Id, "Tags"); err != nil {
		t.Fatal(err)
	}
	if count, err := tagRepo.Query().Count(ctx); err != nil || count != 2 {
		t.Fatalf("tags = %d, err = %v", count, err)
	}
	loaded, err := postRepo.Query().With("Tags").Where("id", post.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Tags) != 0 {
		t.Fatalf("Tags = %d", len(loaded.Tags))
	}

	// 父记录不存在
	if err := userRepo.Unbind(ctx, 999999, "Posts"); err != orm.ErrNotFound {
		t.Fatalf("err = %v", err)
	}
}
