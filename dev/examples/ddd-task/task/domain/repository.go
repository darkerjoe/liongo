package domain

import (
	"context"

	"github.com/darkerjoe/liongo/ddd/event"
	"github.com/darkerjoe/liongo/ddd/search"
)

// Repository 任务仓储端口
type Repository interface {
	Find(ctx context.Context, id string) (*Task, error)
	FindDeleted(ctx context.Context, id string) (*Task, error)
	Save(ctx context.Context, task *Task, projection Projection, events []event.Event) error
	Update(ctx context.Context, task *Task, projection Projection, events []event.Event) error
	Restore(ctx context.Context, task *Task, projection Projection, events []event.Event) error
	Delete(ctx context.Context, id string, projection Projection, events []event.Event) error
	Search(ctx context.Context, query search.Query) (SearchResult, error)
}

// Projection 任务投影端口
type Projection interface {
	Project(task *Task) error
	Remove(id string) error
}

// SearchResult 搜索结果
type SearchResult struct {
	Items []*Task
	Total int64
}

// UnitOfWork 跨用例事务边界
type UnitOfWork interface {
	Within(ctx context.Context, fn func(repo Repository) error) error
}
