package infra

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd/event"
	"github.com/darkerjoe/liongo/ddd/search"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/orm"
)

// Repository 基于 ORM 的任务仓储
type Repository struct {
	db          core.Db
	table       string
	readTable   string
	outboxTable string
}

// NewRepository 创建仓储
func NewRepository(db core.Db) (*Repository, error) {
	return newRepository(db, "ddd_tasks", "ddd_task_views", "ddd_event_outbox")
}

// NewRepositoryWithTable 创建指定表的仓储, 便于测试隔离
func NewRepositoryWithTable(db core.Db, table string) (*Repository, error) {
	return newRepository(db, table, table+"_views", table+"_outbox")
}

func newRepository(db core.Db, table, readTable, outboxTable string) (*Repository, error) {
	if db == nil {
		return nil, errors.New("infra: db is nil")
	}
	if table == "" || readTable == "" || outboxTable == "" {
		return nil, errors.New("infra: table is empty")
	}
	return &Repository{db: db, table: table, readTable: readTable, outboxTable: outboxTable}, nil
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

// FindDeleted 按 ID 查询已软删除任务
func (r *Repository) FindDeleted(ctx context.Context, id string) (*domain.Task, error) {
	repo, err := orm.New[TaskRow](r.db, r.table)
	if err != nil {
		return nil, err
	}
	row, err := repo.Query().Unscoped().Where("id", id).First(ctx)
	if err != nil {
		if errors.Is(err, orm.ErrNotFound) {
			return nil, core.ErrNotFound("task not found", err)
		}
		return nil, err
	}
	return toDomain(row), nil
}

// Restore 恢复软删除任务并重建读模型
func (r *Repository) Restore(ctx context.Context, task *domain.Task, projection domain.Projection, events []event.Event) error {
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
				"deleted_at": nil,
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
			return core.ErrConflict("task was modified, please retry", nil)
		}
		if projection != nil {
			if err := projection.Project(task); err != nil {
				return err
			}
		}
		return r.appendEvents(db, events)
	})
}
func (r *Repository) Save(ctx context.Context, task *domain.Task, projection domain.Projection, events []event.Event) error {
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
			if err := projection.Project(task); err != nil {
				return err
			}
		}
		return r.appendEvents(db, events)
	})
}

// Update 乐观锁更新 + 投影 + 事件落库
func (r *Repository) Update(ctx context.Context, task *domain.Task, projection domain.Projection, events []event.Event) error {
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
			if err := projection.Project(task); err != nil {
				return err
			}
		}
		return r.appendEvents(db, events)
	})
}

// Delete 软删除任务、移除读模型并落库事件
func (r *Repository) Delete(ctx context.Context, id string, projection domain.Projection, events []event.Event) error {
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
		if projection != nil {
			if err := projection.Remove(id); err != nil {
				return err
			}
		}
		return r.appendEvents(db, events)
	})
}

// Within 在同一个事务内执行多个用例
func (r *Repository) Within(ctx context.Context, fn func(repo domain.Repository) error) error {
	return r.db.Transaction(func(tx core.Db) error {
		return fn(&Repository{db: tx, table: r.table, readTable: r.readTable, outboxTable: r.outboxTable})
	})
}

// Search 从读模型执行多条件、字段投影、多列排序搜索
func (r *Repository) Search(ctx context.Context, query search.Query) (domain.SearchResult, error) {
	columns := query.Fields
	if len(columns) == 0 {
		columns = []string{"id", "title", "status", "created_at", "updated_at", "version"}
	}
	allowed := map[string]bool{
		"id": true, "title": true, "status": true,
		"created_at": true, "updated_at": true, "version": true,
	}
	for _, column := range columns {
		if !allowed[column] {
			return domain.SearchResult{}, fmt.Errorf("infra: unsupported select column %q", column)
		}
	}

	conds := make([]string, 0, len(query.Conditions))
	args := make([]any, 0)
	for _, item := range query.Conditions {
		sqls, params := item.BuildPreSql()
		if len(sqls) == 0 {
			continue
		}
		conds = append(conds, "( "+strings.Join(sqls, " AND ")+" )")
		args = append(args, params...)
	}
	where := "1=1"
	if len(conds) > 0 {
		where = strings.Join(conds, " AND ")
	}

	sqlCtx := context.Background()
	if ctx != nil {
		sqlCtx = ctx
	}
	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", r.readTable, where)
	if err := r.db.DB().QueryRowContext(sqlCtx, countSQL, args...).Scan(&total); err != nil {
		return domain.SearchResult{}, err
	}

	selectSQL := fmt.Sprintf("SELECT %s FROM %s WHERE %s", strings.Join(columns, ","), r.readTable, where)
	if len(query.Order) > 0 {
		orders := make([]string, 0, len(query.Order))
		for _, item := range query.Order {
			if !allowed[item.Field] {
				return domain.SearchResult{}, fmt.Errorf("infra: unsupported order column %q", item.Field)
			}
			orders = append(orders, "`"+item.Field+"` "+item.Direction)
		}
		selectSQL += " ORDER BY " + strings.Join(orders, ", ")
	}
	selectArgs := append([]any(nil), args...)
	if query.Limit > 0 {
		selectSQL += " LIMIT ? OFFSET ?"
		selectArgs = append(selectArgs, query.Limit, query.Offset)
	}

	rows, err := r.db.DB().QueryContext(sqlCtx, selectSQL, selectArgs...)
	if err != nil {
		return domain.SearchResult{}, err
	}
	defer rows.Close()

	result := domain.SearchResult{Total: total, Items: make([]*domain.Task, 0)}
	for rows.Next() {
		var row TaskRow
		dest := make([]any, 0, len(columns))
		for _, column := range columns {
			switch column {
			case "id":
				dest = append(dest, &row.Id)
			case "title":
				dest = append(dest, &row.Title)
			case "status":
				dest = append(dest, &row.Status)
			case "created_at":
				dest = append(dest, &row.CreatedAt)
			case "updated_at":
				dest = append(dest, &row.UpdatedAt)
			case "version":
				dest = append(dest, &row.Version)
			}
		}
		if err := rows.Scan(dest...); err != nil {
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

// appendEvents 把领域事件写入 outbox, 与业务数据同事务
func (r *Repository) appendEvents(db core.Db, events []event.Event) error {
	for _, current := range events {
		payload, err := json.Marshal(current.GetAttr())
		if err != nil {
			return err
		}
		_, err = db.Table(r.outboxTable).Insert(map[string]any{
			"event_name":  current.GetName(),
			"payload":     string(payload),
			"occurred_at": current.GetOccurredOn(),
		})
		if err != nil {
			return err
		}
	}
	return nil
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
