// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：relation_test.go
// +----------------------------------------------------------------------

package orm_test

import (
	"context"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/orm"
)

// User 一个用户有多篇文章, 一个资料
type User struct {
	orm.Model
	Name    string   `db:"name"`
	Posts   []Post   `db:"-" relation:"hasMany,table=orm_posts,foreignKey=user_id"`
	Profile *Profile `db:"-" relation:"hasOne,table=orm_profiles,foreignKey=user_id"`
}

// Profile 用户资料(一对一)
type Profile struct {
	orm.Model
	UserId int64  `db:"user_id"`
	Bio    string `db:"bio"`
}

// Post 文章属于用户, 并有多对多标签
type Post struct {
	orm.Model
	UserId int64  `db:"user_id"`
	Title  string `db:"title"`
	User   *User  `db:"-" relation:"belongsTo,table=orm_users,foreignKey=user_id"`
	Tags   []Tag  `db:"-" relation:"manyToMany,table=orm_tags,joinTable=orm_post_tags,joinLocalKey=post_id,joinRelatedKey=tag_id"`
}

// Tag 标签
type Tag struct {
	orm.Model
	Name string `db:"name"`
}

// SoftItem 软删除模型
type SoftItem struct {
	orm.Model
	Name      string     `db:"name"`
	DeletedAt *time.Time `db:"deleted_at" soft:"true"`
}

// Doc 字符串主键模型
type Doc struct {
	Id        string    `db:"id" pk:"true"`
	Title     string    `db:"title"`
	CreatedAt time.Time `db:"created_at" created:"true"`
	UpdatedAt time.Time `db:"updated_at" updated:"true"`
	Items     []DocItem `db:"-" relation:"hasMany,table=orm_doc_items,foreignKey=doc_id"`
}

// DocItem 字符串主键子模型
type DocItem struct {
	Id        string    `db:"id" pk:"true"`
	DocId     string    `db:"doc_id"`
	Name      string    `db:"name"`
	CreatedAt time.Time `db:"created_at" created:"true"`
	UpdatedAt time.Time `db:"updated_at" updated:"true"`
}

func truncate(t *testing.T, tables ...string) {
	t.Helper()
	for _, table := range tables {
		if _, err := testDB.DB().Exec("TRUNCATE TABLE " + table); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRelationsPreload(t *testing.T) {
	truncate(t, "orm_users", "orm_posts", "orm_tags", "orm_post_tags", "orm_profiles")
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

	alice := &User{Name: "alice"}
	bob := &User{Name: "bob"}
	if err := userRepo.Create(ctx, alice); err != nil {
		t.Fatal(err)
	}
	if err := userRepo.Create(ctx, bob); err != nil {
		t.Fatal(err)
	}

	post1 := &Post{UserId: alice.Id, Title: "alice-1"}
	post2 := &Post{UserId: alice.Id, Title: "alice-2"}
	post3 := &Post{UserId: bob.Id, Title: "bob-1"}
	for _, post := range []*Post{post1, post2, post3} {
		if err := postRepo.Create(ctx, post); err != nil {
			t.Fatal(err)
		}
	}

	goTag := &Tag{Name: "go"}
	dbTag := &Tag{Name: "db"}
	if err := tagRepo.Create(ctx, goTag); err != nil {
		t.Fatal(err)
	}
	if err := tagRepo.Create(ctx, dbTag); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.DB().Exec(
		"INSERT INTO orm_post_tags (post_id, tag_id) VALUES (?, ?), (?, ?)",
		post1.Id, goTag.Id, post1.Id, dbTag.Id,
	); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.DB().Exec(
		"INSERT INTO orm_post_tags (post_id, tag_id) VALUES (?, ?)",
		post2.Id, goTag.Id,
	); err != nil {
		t.Fatal(err)
	}

	profileRepo, err := orm.New[Profile](testDB, "orm_profiles")
	if err != nil {
		t.Fatal(err)
	}
	if err := profileRepo.Create(ctx, &Profile{UserId: alice.Id, Bio: "alice bio"}); err != nil {
		t.Fatal(err)
	}

	posts, err := postRepo.Query().With("User", "Tags").Order("id", "ASC").All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 3 {
		t.Fatalf("posts = %d", len(posts))
	}
	if posts[0].User == nil || posts[0].User.Name != "alice" {
		t.Fatalf("belongsTo 预加载失败: %+v", posts[0].User)
	}
	if len(posts[0].Tags) != 2 || len(posts[1].Tags) != 1 || len(posts[2].Tags) != 0 {
		t.Fatalf("manyToMany 预加载失败: %d/%d/%d", len(posts[0].Tags), len(posts[1].Tags), len(posts[2].Tags))
	}

	users, err := userRepo.Query().With("Posts", "Profile").Order("id", "ASC").All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users[0].Posts) != 2 || len(users[1].Posts) != 1 {
		t.Fatalf("hasMany 预加载失败: %d/%d", len(users[0].Posts), len(users[1].Posts))
	}
	if users[0].Profile == nil || users[0].Profile.Bio != "alice bio" {
		t.Fatalf("hasOne 预加载失败: %+v", users[0].Profile)
	}
	if users[1].Profile != nil {
		t.Fatalf("bob 不应有 profile: %+v", users[1].Profile)
	}

	// 嵌套预加载: Post -> User -> Profile
	nestedPosts, err := postRepo.Query().With("User.Profile").Order("id", "ASC").All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if nestedPosts[0].User == nil || nestedPosts[0].User.Profile == nil {
		t.Fatalf("User.Profile 嵌套预加载失败: %+v", nestedPosts[0].User)
	}
	if nestedPosts[0].User.Profile.Bio != "alice bio" {
		t.Fatalf("Profile.Bio = %q", nestedPosts[0].User.Profile.Bio)
	}

	// 嵌套预加载: User -> Posts -> Tags
	nestedUsers, err := userRepo.Query().With("Posts.Tags").Order("id", "ASC").All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(nestedUsers[0].Posts) != 2 {
		t.Fatalf("Posts = %d", len(nestedUsers[0].Posts))
	}
	tagCount := 0
	for _, post := range nestedUsers[0].Posts {
		tagCount += len(post.Tags)
	}
	if tagCount != 3 {
		t.Fatalf("Posts.Tags 预加载数量 = %d, want 3", tagCount)
	}
}

func TestCascadeSave(t *testing.T) {
	truncate(t, "orm_users", "orm_posts", "orm_tags", "orm_post_tags", "orm_profiles")
	ctx := context.Background()

	userRepo, err := orm.New[User](testDB, "orm_users")
	if err != nil {
		t.Fatal(err)
	}
	postRepo, err := orm.New[Post](testDB, "orm_posts")
	if err != nil {
		t.Fatal(err)
	}

	// belongsTo: 新用户与新文章一起保存
	post := &Post{Title: "cascade-post", User: &User{Name: "cascade-user"}}
	if err := postRepo.SaveCascade(ctx, post, "User"); err != nil {
		t.Fatal(err)
	}
	if post.Id == 0 || post.User.Id == 0 || post.UserId != post.User.Id {
		t.Fatalf("belongsTo 级联失败: post=%+v user=%+v", post, post.User)
	}

	// hasMany: 用户与多篇文章一起保存
	user := &User{Name: "with-posts", Posts: []Post{{Title: "p1"}, {Title: "p2"}}}
	if err := userRepo.SaveCascade(ctx, user, "Posts"); err != nil {
		t.Fatal(err)
	}
	if user.Id == 0 || len(user.Posts) != 2 || user.Posts[0].Id == 0 || user.Posts[1].Id == 0 {
		t.Fatalf("hasMany 级联失败: %+v", user)
	}
	for _, child := range user.Posts {
		if child.UserId != user.Id {
			t.Fatalf("子记录外键 = %d, want %d", child.UserId, user.Id)
		}
	}

	// manyToMany: 文章与新标签一起保存
	tagged := &Post{Title: "tagged", Tags: []Tag{{Name: "new-a"}, {Name: "new-b"}}}
	if err := postRepo.SaveCascade(ctx, tagged, "Tags"); err != nil {
		t.Fatal(err)
	}
	loaded, err := postRepo.Query().With("Tags").Where("id", tagged.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Tags) != 2 {
		t.Fatalf("manyToMany 级联失败: %+v", loaded.Tags)
	}

	// 回读确认库内数据
	foundUser, err := userRepo.Query().With("Posts").Where("id", user.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(foundUser.Posts) != 2 {
		t.Fatalf("hasMany 回读失败: %d", len(foundUser.Posts))
	}
}

func TestSoftDelete(t *testing.T) {
	truncate(t, "orm_soft_items")
	repo, err := orm.New[SoftItem](testDB, "orm_soft_items")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	item := &SoftItem{Name: "temp"}
	if err := repo.Create(ctx, item); err != nil {
		t.Fatal(err)
	}
	if affected, err := repo.Delete(ctx, item.Id); err != nil || affected != 1 {
		t.Fatalf("delete affected=%d err=%v", affected, err)
	}
	if _, err := repo.Find(ctx, item.Id); err != orm.ErrNotFound {
		t.Fatalf("软删除后 Find err = %v", err)
	}

	total, err := repo.Query().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Fatalf("默认 Count = %d", total)
	}

	found, err := repo.Query().Unscoped().Where("id", item.Id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if found.DeletedAt == nil {
		t.Fatal("Unscoped 应返回软删除记录")
	}
}

func TestCascadeRollback(t *testing.T) {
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

	// 父记录先插入, 子记录更新一个不存在的 ID -> 0 行受影响 -> 整体回滚
	user := &User{
		Name: "rollback-user",
		Posts: []Post{{
			Model: orm.Model{Id: 999999},
			Title: "missing",
		}},
	}
	if err := userRepo.SaveCascade(ctx, user, "Posts"); err == nil {
		t.Fatal("子记录失败时应返回错误")
	}

	total, err := userRepo.Query().Where("name", "rollback-user").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Fatalf("父记录应回滚, 实际 count=%d", total)
	}
	posts, err := postRepo.Query().Where("title", "missing").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if posts != 0 {
		t.Fatalf("子记录应回滚, 实际 count=%d", posts)
	}
}

func TestRelationUnknown(t *testing.T) {
	repo, err := orm.New[User](testDB, "orm_users")
	if err != nil {
		t.Fatal(err)
	}
	_, err = repo.Query().With("NotExists").All(context.Background())
	if err == nil {
		t.Fatal("未知关系应报错")
	}
}
