package infra

import (
	"log"

	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
)

// TaskProjection 任务读模型投影
type TaskProjection struct{}

// NewTaskProjection 创建投影
func NewTaskProjection() *TaskProjection {
	return &TaskProjection{}
}

var _ domain.Projection = (*TaskProjection)(nil)

// Project 投影任务创建事件
func (p *TaskProjection) Project(task *domain.Task) error {
	if task == nil {
		return nil
	}
	log.Printf("projection: task created id=%s title=%q", task.Id, task.Title)
	return nil
}
