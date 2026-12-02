package domain

import (
	"strings"
	"time"

	"github.com/darkerjoe/liongo/core"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
)

// Task 任务聚合根
type Task struct {
	dddmodel.EntityBase
	Id        string
	Title     string
	Status    string
	CreatedAt time.Time
}

// NewTask 创建任务并记录 TaskWasCreated
func NewTask(title, status string) (*Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, core.ErrBadRequest("title is required", nil)
	}
	if len(title) > 128 {
		return nil, core.ErrBadRequest("title is too long", nil)
	}
	if status == "" {
		status = "todo"
	}
	if !validStatus(status) {
		return nil, core.ErrBadRequest("invalid status", nil)
	}

	task := &Task{
		Title:     title,
		Status:    status,
		CreatedAt: time.Now().UTC(),
	}
	id, ok := task.NewEntityId()
	if !ok {
		return nil, core.ErrInternal("generate task id failed", nil)
	}
	task.EntityId = id
	task.Id = id.GetId()
	task.Initialize(task.attrs(), nil)

	if err := task.RecordAndPublisherEvent(task, NewTaskWasCreated(task.Id, task.Title), false); err != nil {
		return nil, err
	}
	return task, nil
}

// GetEntityAttr 返回当前实体属性
func (t *Task) GetEntityAttr() map[string]any {
	return t.attrs()
}

func (t *Task) attrs() map[string]any {
	return map[string]any{
		"id":         t.Id,
		"title":      t.Title,
		"status":     t.Status,
		"created_at": t.CreatedAt,
	}
}

func validStatus(status string) bool {
	switch status {
	case "todo", "doing", "done":
		return true
	default:
		return false
	}
}
