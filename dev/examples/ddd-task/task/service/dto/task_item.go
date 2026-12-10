package dto

import (
	"time"

	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
)

// TaskItem 任务响应
type TaskItem struct {
	Id        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int64     `json:"version"`
}

// NewTaskItem 从实体生成任务响应
func NewTaskItem(task *domain.Task) *TaskItem {
	if task == nil {
		return nil
	}
	return &TaskItem{
		Id:        task.Id,
		Title:     task.Title,
		Status:    task.Status,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
		Version:   task.Version,
	}
}

// DeleteResponse 删除响应
type DeleteResponse struct {
	Id string `json:"id"`
}

// PatchResult PATCH 单操作结果
type PatchResult struct {
	Op   string `json:"op"`
	Data any    `json:"data"`
}
