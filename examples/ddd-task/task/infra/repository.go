package infra

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/search"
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

// Find 按 ID 查询任务
func (r *Repository) Find(ctx context.Context, id string) (*domain.Task, error) {
	repo, err := orm.New[TaskRow](r.db, r.table)
	if err != nil {
		return nil, err
	}
	row, err := repo.Find(ctx, id)
	if err != nil {
		if errors.Is(err, orm.ErrNotFound) {
			return nil, core.ErrNotFound("task not found", err)
		}
		return nil, err
	}
	return toDomain(row), nil
}

// Save 在事务内执行插入 + 投影
func (r *Repository) Save(ctx context.Context, task *domain.Task, projection domain.Projection) error {
	if task == nil {
		return errors.New("infra: task is nil")
	}
	return r.db.Transaction(func(tx core.Db) error {
		repo, err := orm.New[TaskRow](tx, r.table)
		if err != nil {
			return err
		}
		if err := repo.Create(ctx, toRow(task)); err != nil {
			return err
		}
		if projection != nil {
			return projection.Project(task)
		}
		return nil
	})
}

// Update 在事务内执行更新 + 投影
func (r *Repository) Update(ctx context.Context, task *domain.Task, projection domain.Projection) error {
	if task == nil {
		return errors.New("infra: task is nil")
	}
	return r.db.Transaction(func(tx core.Db) error {
		repo, err := orm.New[TaskRow](tx, r.table)
		if err != nil {
			return err
		}
		affected, err := repo.Update(ctx, toRow(task))
		if err != nil {
			return err
		}
		if affected == 0 {
			return core.ErrNotFound("task not found", nil)
		}
		if projection != nil {
			return projection.Project(task)
		}
		return nil
	})
}

// Delete 物理删除任务
func (r *Repository) Delete(ctx context.Context, id string) error {
	repo, err := orm.New[TaskRow](r.db, r.table)
	if err != nil {
		return err
	}
	affected, err := repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if affected == 0 {
		return core.ErrNotFound("task not found", nil)
	}
	return nil
}

// Search 执行多条件搜索
func (r *Repository) Search(ctx context.Context, query search.Query) (domain.SearchResult, error) {
	base := r.db.Table(r.table)
	if ctx != nil {
		base = base.SetContext(ctx)
	}
	if len(query.Conditions) > 0 {
		base = base.Condition(query.Conditions)
	}
	total, err := base.Count()
	if err != nil {
		return domain.SearchResult{}, err
	}

	selectDB := r.db.Table(r.table)
	if ctx != nil {
		selectDB = selectDB.SetContext(ctx)
	}
	if len(query.Conditions) > 0 {
		selectDB = selectDB.Condition(query.Conditions)
	}
	if len(query.Order) > 0 {
		orders := make(map[string]string, len(query.Order))
		for _, item := range query.Order {
			orders[item.Field] = item.Direction
		}
		selectDB = selectDB.Order(orders, false)
	}
	if query.Limit > 0 {
		selectDB = selectDB.Limit(query.Limit)
	}
	if query.Offset > 0 {
		selectDB = selectDB.Offset(query.Offset)
	}
	rows, err := selectDB.Select()
	if err != nil {
		return domain.SearchResult{}, err
	}
	defer rows.Close()

	result := domain.SearchResult{Total: total, Items: make([]*domain.Task, 0)}
	for rows.Next() {
		var row TaskRow
		if err := rows.Scan(&row.Id, &row.Title, &row.Status, &row.CreatedAt, &row.UpdatedAt); err != nil {
			return domain.SearchResult{}, err
		}
		result.Items = append(result.Items, toDomain(&row))
	}
	if err := rows.Err(); err != nil {
		return domain.SearchResult{}, err
	}
	return result, nil
}

func toRow(task *domain.Task) *TaskRow {
	return &TaskRow{
		Id:        task.Id,
		Title:     task.Title,
		Status:    task.Status,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}
}

func toDomain(row *TaskRow) *domain.Task {
	if row == nil {
		return nil
	}
	return &domain.Task{
		Id:        row.Id,
		Title:     row.Title,
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
