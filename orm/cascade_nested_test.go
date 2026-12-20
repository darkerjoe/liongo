// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：cascade_nested_test.go
// +----------------------------------------------------------------------

package orm_test

import (
	"context"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/orm"
)

// SoftParent 软删除子模型的父记录
type SoftParent struct {
	orm.Model
	Name     string      `db:"name"`
	Children []SoftChild `db:"-" relation:"hasMany,table=orm_soft_children,foreignKey=parent_id"`
}

// SoftChild 带软删除的子记录
type SoftChild struct {
	orm.Model
	ParentId  int64      `db:"parent_id"`
	Name      string     `db:"name"`
	DeletedAt *time.Time `db:"deleted_at" soft:"true"`
}

func TestCascadeNestedSave(t *testing.T) {
	truncate(t, "orm_users", "orm_posts", "orm_tags", "orm_post_tags")
	ctx := context.Background()

	userRepo, err := orm.New[User](testDB, "orm_users")
	if err != nil {
		t.Fatal(err)
	}
	user := &User{
		Name: "nested-user",
		Posts: []Post{{
			Title: "nested-post",
			Tags:  []Tag{{Name: "nested-a"}, {Name: "nested-b"}},
		}},
	}
	if err := userRepo.SaveCascade(ctx, user, "Posts.Tags"); err != nil {
		t.Fatal(err)
	}
	if user.Id == 0 || len(user.Posts) != 1 || user.Posts[0].Id == 0 {
		t.Fatalf("nested save 失败: %+v", user)
	}

	loaded, err := userRepo.Query().With("Posts.Tags").Where("id", user.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Posts) != 1 || len(loaded.Posts[0].Tags) != 2 {
		t.Fatalf("nested 回读失败: posts=%d tags=%d", len(loaded.Posts), len(loaded.Posts[0].Tags))
	}
}

func TestCascadeSoftChildFilters(t *testing.T) {
	truncate(t, "orm_soft_parents", "orm_soft_children")
	ctx := context.Background()

	parentRepo, err := orm.New[SoftParent](testDB, "orm_soft_parents")
	if err != nil {
		t.Fatal(err)
	}
	childRepo, err := orm.New[SoftChild](testDB, "orm_soft_children")
	if err != nil {
		t.Fatal(err)
	}

	// Unbind 只处理未删除的子记录
	parent := &SoftParent{Name: "p1", Children: []SoftChild{{Name: "c1"}, {Name: "c2"}}}
	if err := parentRepo.SaveCascade(ctx, parent, "Children"); err != nil {
		t.Fatal(err)
	}
	deletedChild := parent.Children[0]
	activeChild := parent.Children[1]
	if _, err := childRepo.Delete(ctx, deletedChild.Id); err != nil {
		t.Fatal(err)
	}
	if err := parentRepo.Unbind(ctx, parent.Id, "Children"); err != nil {
		t.Fatal(err)
	}
	stale, err := childRepo.Query().Unscoped().Where("id", deletedChild.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stale.ParentId != parent.Id {
		t.Fatalf("已删除子记录外键被修改: %d", stale.ParentId)
	}
	active, err := childRepo.Find(ctx, activeChild.Id)
	if err != nil {
		t.Fatal(err)
	}
	if active.ParentId != 0 {
		t.Fatalf("未删除子记录外键 = %d, want 0", active.ParentId)
	}

	// DeleteCascade 只软删除未删除的子记录
	parent2 := &SoftParent{Name: "p2", Children: []SoftChild{{Name: "c3"}, {Name: "c4"}}}
	if err := parentRepo.SaveCascade(ctx, parent2, "Children"); err != nil {
		t.Fatal(err)
	}
	alreadyDeleted := parent2.Children[0]
	active2 := parent2.Children[1]
	if _, err := childRepo.Delete(ctx, alreadyDeleted.Id); err != nil {
		t.Fatal(err)
	}
	before, err := childRepo.Query().Unscoped().Where("id", alreadyDeleted.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	beforeAt := before.DeletedAt.UnixNano()

	if err := parentRepo.DeleteCascade(ctx, parent2.Id, "Children"); err != nil {
		t.Fatal(err)
	}
	if _, err := parentRepo.Find(ctx, parent2.Id); err != orm.ErrNotFound {
		t.Fatalf("父记录应删除, err = %v", err)
	}
	still, err := childRepo.Query().Unscoped().Where("id", alreadyDeleted.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if still.DeletedAt.UnixNano() != beforeAt {
		t.Fatal("已删除子记录不应被再次更新")
	}
	removed, err := childRepo.Find(ctx, active2.Id)
	if !isNotFound(err) {
		t.Fatalf("未删除子记录应被软删除, got item=%+v err=%v", removed, err)
	}
	unscoped, err := childRepo.Query().Unscoped().Where("id", active2.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if unscoped.DeletedAt == nil {
		t.Fatal("未删除子记录应写入 deleted_at")
	}
}

func isNotFound(err error) bool {
	return err == orm.ErrNotFound
}
