package service

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
)

// Restore 恢复软删除任务
type Restore struct {
	repo       domain.Repository
	projection domain.Projection
}

// NewRestore 构造用例服务
func NewRestore(repo domain.Repository, projection domain.Projection) *Restore {
	return &Restore{repo: repo, projection: projection}
}

var _ ddd.Service = (*Restore)(nil)

// Execute 执行恢复
func (s *Restore) Execute(ctx context.Context, in ddd.Input) (any, error) {
	id := taskID(in)
	if id == "" {
		return nil, core.ErrBadRequest("task id is required", nil)
	}
	task, err := s.Internal(ctx, id)
	if err != nil {
		return nil, err
	}
	return dto.NewTaskItem(task), nil
}

// Internal 强类型内部调用
func (s *Restore) Internal(ctx context.Context, id string) (*domain.Task, error) {
	task, err := s.repo.FindDeleted(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := task.Restore(); err != nil {
		return nil, err
	}
	if err := s.repo.Restore(ctx, task, s.projection, task.GetEvents()); err != nil {
		if _, ok := core.AsAppError(err); ok {
			return nil, err
		}
		return nil, core.ErrInternal("restore task failed", err)
	}
	task.ClearEvents()
	return task, nil
}
