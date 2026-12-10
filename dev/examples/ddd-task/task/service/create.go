package service

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
)

// Create 创建任务用例
type Create struct {
	repo       domain.Repository
	projection domain.Projection
}

// NewCreate 构造用例服务
func NewCreate(repo domain.Repository, projection domain.Projection) *Create {
	return &Create{repo: repo, projection: projection}
}

var _ ddd.Service = (*Create)(nil)

// Execute 执行用例
func (s *Create) Execute(ctx context.Context, in ddd.Input) (any, error) {
	var req dto.CreateRequest
	if err := req.Parse(in.Params); err != nil {
		return nil, core.ErrBadRequest("invalid request", err)
	}
	task, err := s.Internal(ctx, req)
	if err != nil {
		return nil, err
	}
	return dto.NewTaskItem(task), nil
}

// Internal 强类型内部调用
func (s *Create) Internal(ctx context.Context, req dto.CreateRequest) (*domain.Task, error) {
	if errs := req.Validate(); len(errs) > 0 {
		return nil, core.ErrBadRequest("validation failed", dto.ErrMessage(errs))
	}

	task, err := domain.NewTask(req.Title, req.Status)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, task, s.projection, task.GetEvents()); err != nil {
		return nil, core.ErrInternal("save task failed", err)
	}
	task.ClearEvents()
	return task, nil
}
