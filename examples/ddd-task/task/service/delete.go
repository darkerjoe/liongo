package service

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service/dto"
)

// Delete 删除任务用例
type Delete struct {
	repo       domain.Repository
	publisher  dddmodel.Publisher
	projection domain.Projection
}

// NewDelete 构造用例服务
func NewDelete(repo domain.Repository, publisher dddmodel.Publisher, projection domain.Projection) *Delete {
	return &Delete{repo: repo, publisher: publisher, projection: projection}
}

var _ ddd.Service = (*Delete)(nil)

// Execute 执行用例
func (s *Delete) Execute(ctx context.Context, in ddd.Input) (any, error) {
	id := taskID(in)
	if id == "" {
		return nil, core.ErrBadRequest("task id is required", nil)
	}
	if err := s.Internal(ctx, id); err != nil {
		return nil, err
	}
	return dto.DeleteResponse{Id: id}, nil
}

// Internal 强类型内部调用
func (s *Delete) Internal(ctx context.Context, id string) error {
	task, err := s.repo.Find(ctx, id)
	if err != nil {
		return err
	}
	if err := task.Delete(); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id, s.projection); err != nil {
		if _, ok := core.AsAppError(err); ok {
			return err
		}
		return core.ErrInternal("delete task failed", err)
	}
	if err := publish(s.publisher, task); err != nil {
		return err
	}
	task.ClearEvents()
	return nil
}
