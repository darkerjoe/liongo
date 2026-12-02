package service

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service/dto"
)

// Create 创建任务用例
type Create struct {
	repo       domain.Repository
	publisher  dddmodel.Publisher
	projection domain.Projection
}

// NewCreate 构造用例服务
func NewCreate(repo domain.Repository, publisher dddmodel.Publisher, projection domain.Projection) *Create {
	return &Create{repo: repo, publisher: publisher, projection: projection}
}

var _ ddd.Service = (*Create)(nil)

// Execute 执行用例
func (s *Create) Execute(ctx context.Context, in ddd.Input) (any, error) {
	var req dto.CreateRequest
	if err := req.Parse(in.Params); err != nil {
		return nil, core.ErrBadRequest("invalid request", err)
	}
	if errs := req.Validate(); len(errs) > 0 {
		return nil, core.ErrBadRequest("validation failed", dto.ErrMessage(errs))
	}

	task, err := domain.NewTask(req.Title, req.Status)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, task, s.projection); err != nil {
		return nil, core.ErrInternal("save task failed", err)
	}

	if s.publisher != nil {
		if errs := s.publisher.Publish(task); len(errs) > 0 {
			return nil, core.ErrInternal("publish task event failed", errors.Join(errs...))
		}
	}
	task.ClearEvents()

	return dto.NewCreateResponse(task), nil
}
