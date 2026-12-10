package infra

import (
	"errors"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
)

// TaskProjection 任务读模型投影
type TaskProjection struct {
	db    core.Db
	table string
}

// NewTaskProjection 创建投影
func NewTaskProjection(db core.Db) (*TaskProjection, error) {
	return NewTaskProjectionWithTable(db, "ddd_task_views")
}

// NewTaskProjectionWithTable 创建指定读模型表的投影
func NewTaskProjectionWithTable(db core.Db, table string) (*TaskProjection, error) {
	if db == nil {
		return nil, errors.New("infra: db is nil")
	}
	if table == "" {
		return nil, errors.New("infra: projection table is empty")
	}
	return &TaskProjection{db: db, table: table}, nil
}

var _ domain.Projection = (*TaskProjection)(nil)

// Project 写入/更新读模型
func (p *TaskProjection) Project(task *domain.Task) error {
	if task == nil {
		return nil
	}
	data := map[string]any{
		"id":         task.Id,
		"title":      task.Title,
		"status":     task.Status,
		"created_at": task.CreatedAt,
		"updated_at": task.UpdatedAt,
		"version":    task.Version,
	}
	exists, err := p.db.Table(p.table).Where(map[string]any{"id": task.Id}).Count()
	if err != nil {
		return err
	}
	if exists > 0 {
		_, err = p.db.Table(p.table).Where(map[string]any{"id": task.Id}).Update(data)
		return err
	}
	_, err = p.db.Table(p.table).Insert(data)
	return err
}

// Remove 删除读模型
func (p *TaskProjection) Remove(id string) error {
	_, err := p.db.Table(p.table).Where(map[string]any{"id": id}).Delete(nil)
	return err
}
