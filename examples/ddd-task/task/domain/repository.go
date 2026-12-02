package domain

import "context"

// Repository 任务仓储端口
type Repository interface {
	Save(ctx context.Context, task *Task, projection Projection) error
}

// Projection 任务投影端口
type Projection interface {
	Project(task *Task) error
}
