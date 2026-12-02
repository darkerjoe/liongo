package infra

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/orm"
)

// Repository 基于 ORM 的任务仓储
type Repository struct {
	db    core.Db
	table string
}

// NewRepository 创建仓储
func NewRepository(db core.Db) (*Repository, error) {
	if db == nil {
		return nil, errors.New("infra: db is nil")
	}
	return &Repository{db: db, table: "ddd_tasks"}, nil
}

var _ domain.Repository = (*Repository)(nil)

// Save 在事务内执行投影 + 插入
func (r *Repository) Save(ctx context.Context, task *domain.Task, projection domain.Projection) error {
	if task == nil {
		return errors.New("infra: task is nil")
	}
	return r.db.Transaction(func(tx core.Db) error {
		repo, err := orm.New[TaskRow](tx, r.table)
		if err != nil {
			return err
		}
		row := &TaskRow{
			Id:        task.Id,
			Title:     task.Title,
			Status:    task.Status,
			CreatedAt: task.CreatedAt,
			UpdatedAt: task.CreatedAt,
		}
		if err := repo.Create(ctx, row); err != nil {
			return err
		}
		if projection != nil {
			if err := projection.Project(task); err != nil {
				return err
			}
		}
		return nil
	})
}
