package dto

import (
	"time"

	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
)

// CreateResponse 创建任务响应
type CreateResponse struct {
	Id        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// NewCreateResponse 从实体生成响应
func NewCreateResponse(task *domain.Task) *CreateResponse {
	if task == nil {
		return nil
	}
	return &CreateResponse{
		Id:        task.Id,
		Title:     task.Title,
		Status:    task.Status,
		CreatedAt: task.CreatedAt,
	}
}
