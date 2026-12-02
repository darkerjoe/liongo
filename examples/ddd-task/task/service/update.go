package service

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service/dto"
)

// Update 更新任务用例
type Update struct {
	repo       domain.Repository
	publisher  dddmodel.Publisher
	projection domain.Projection
}

// NewUpdate 构造用例服务
func NewUpdate(repo domain.Repository, publisher dddmodel.Publisher, projection domain.Projection) *Update {
	return &Update{repo: repo, publisher: publisher, projection: projection}
}

var _ ddd.Service = (*Update)(nil)

// Execute 执行用例
func (s *Update) Execute(ctx context.Context, in ddd.Input) (any, error) {
	id := taskID(in)
	if id == "" {
		return nil, core.ErrBadRequest("task id is required", nil)
	}
	var req dto.UpdateRequest
	if err := req.Parse(in.Params); err != nil {
		return nil, core.ErrBadRequest("invalid request", err)
	}
	task, err := s.Internal(ctx, id, req)
	if err != nil {
		return nil, err
	}
	return dto.NewTaskItem(task), nil
}

// Internal 强类型内部调用
func (s *Update) Internal(ctx context.Context, id string, req dto.UpdateRequest) (*domain.Task, error) {
	if errs := req.Validate(); len(errs) > 0 {
		return nil, core.ErrBadRequest("validation failed", dto.ErrMessage(errs))
	}
	task, err := s.repo.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := task.Update(req.Title, req.Status); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, task, s.projection); err != nil {
		if _, ok := core.AsAppError(err); ok {
			return nil, err
		}
		return nil, core.ErrInternal("update task failed", err)
	}
	if err := publish(s.publisher, task); err != nil {
		return nil, err
	}
	task.ClearEvents()
	return task, nil
}
