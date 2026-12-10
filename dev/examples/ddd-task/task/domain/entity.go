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
	UpdatedAt time.Time
	Version   int64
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
	if !ValidStatus(status) {
		return nil, core.ErrBadRequest("invalid status", nil)
	}

	now := time.Now().UTC()
	task := &Task{
		Title:     title,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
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

// Update 更新任务并记录 TaskWasUpdated
func (t *Task) Update(title, status *string) error {
	changed := false
	if title != nil {
		value := strings.TrimSpace(*title)
		if value == "" {
			return core.ErrBadRequest("title is required", nil)
		}
		if len(value) > 128 {
			return core.ErrBadRequest("title is too long", nil)
		}
		if value != t.Title {
			t.Title = value
			changed = true
		}
	}
	if status != nil {
		if !ValidStatus(*status) {
			return core.ErrBadRequest("invalid status", nil)
		}
		if *status != t.Status {
			t.Status = *status
			changed = true
		}
	}
	if !changed {
		return nil
	}
	t.UpdatedAt = time.Now().UTC()
	t.Version++
	return t.RecordAndPublisherEvent(t, NewTaskWasUpdated(t.Id, t.Title, t.Status), false)
}

// Delete 记录任务删除事件
func (t *Task) Delete() error {
	return t.RecordAndPublisherEvent(t, NewTaskWasDeleted(t.Id), false)
}

// Restore 恢复软删除任务并记录事件
func (t *Task) Restore() error {
	t.UpdatedAt = time.Now().UTC()
	t.Version++
	return t.RecordAndPublisherEvent(t, NewTaskWasRestored(t.Id), false)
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
		"updated_at": t.UpdatedAt,
		"version":    t.Version,
	}
}

func ValidStatus(status string) bool {
	switch status {
	case "todo", "doing", "done":
		return true
	default:
		return false
	}
}
