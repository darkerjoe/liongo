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
	return NewRepositoryWithTable(db, "ddd_tasks")
}

// NewRepositoryWithTable 创建指定表的仓储, 便于测试隔离
func NewRepositoryWithTable(db core.Db, table string) (*Repository, error) {
	if db == nil {
		return nil, errors.New("infra: db is nil")
	}
	if table == "" {
		return nil, errors.New("infra: table is empty")
	}
	return &Repository{db: db, table: table}, nil
}

var _ domain.Repository = (*Repository)(nil)
var _ domain.UnitOfWork = (*Repository)(nil)

// Find 按 ID 查询未删除任务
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
	return r.run(func(db core.Db) error {
		repo, err := orm.New[TaskRow](db, r.table)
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

// Update 乐观锁更新 + 投影
func (r *Repository) Update(ctx context.Context, task *domain.Task, projection domain.Projection) error {
	if task == nil {
		return errors.New("infra: task is nil")
	}
	expectedVersion := task.Version - 1
	if task.Version <= 0 {
		expectedVersion = 0
	}
	return r.run(func(db core.Db) error {
		result, err := db.Table(r.table).
			Where(map[string]any{"id": task.Id, "version": expectedVersion}).
			Update(map[string]any{
				"title":      task.Title,
				"status":     task.Status,
				"updated_at": task.UpdatedAt,
				"version":    task.Version,
			})
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			exists, err := db.Table(r.table).Where(map[string]any{"id": task.Id}).Count()
			if err != nil {
				return err
			}
			if exists > 0 {
				return core.ErrConflict("task was modified, please retry", nil)
			}
			return core.ErrNotFound("task not found", nil)
		}
		if projection != nil {
			return projection.Project(task)
		}
		return nil
	})
}

// Delete 软删除任务
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.run(func(db core.Db) error {
		repo, err := orm.New[TaskRow](db, r.table)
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
	})
}

// Within 在同一个事务内执行多个用例
func (r *Repository) Within(ctx context.Context, fn func(repo domain.Repository) error) error {
	return r.db.Transaction(func(tx core.Db) error {
		return fn(&Repository{db: tx, table: r.table})
	})
}

// Search 执行多条件搜索, 自动过滤软删除
func (r *Repository) Search(ctx context.Context, query search.Query) (domain.SearchResult, error) {
	conditions := append([]core.DbCondition{notDeletedCondition{}}, query.Conditions...)

	base := r.db.Table(r.table)
	if ctx != nil {
		base = base.SetContext(ctx)
	}
	base = base.Condition(conditions)
	total, err := base.Count()
	if err != nil {
		return domain.SearchResult{}, err
	}

	selectDB := r.db.Table(r.table)
	if ctx != nil {
		selectDB = selectDB.SetContext(ctx)
	}
	selectDB = selectDB.
		Field("id,title,status,created_at,updated_at,deleted_at,version").
		Condition(conditions)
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
		if err := rows.Scan(&row.Id, &row.Title, &row.Status, &row.CreatedAt, &row.UpdatedAt, &row.DeletedAt, &row.Version); err != nil {
			return domain.SearchResult{}, err
		}
		result.Items = append(result.Items, toDomain(&row))
	}
	if err := rows.Err(); err != nil {
		return domain.SearchResult{}, err
	}
	return result, nil
}

func (r *Repository) run(fn func(core.Db) error) error {
	if checker, ok := r.db.(interface{ InTransaction() bool }); ok && checker.InTransaction() {
		return fn(r.db)
	}
	return r.db.Transaction(fn)
}

func toRow(task *domain.Task) *TaskRow {
	return &TaskRow{
		Id:        task.Id,
		Title:     task.Title,
		Status:    task.Status,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
		Version:   task.Version,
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
		Version:   row.Version,
	}
}

// notDeletedCondition 软删除过滤
type notDeletedCondition struct{}

func (notDeletedCondition) BuildPreSql() ([]string, []any) {
	return []string{"deleted_at IS NULL"}, nil
}

func (notDeletedCondition) BuildStrSql() string { return "deleted_at IS NULL" }
