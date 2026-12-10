package service

import (
	"context"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
)

// Patch PATCH 用例: 所有操作在同一事务内执行
type Patch struct {
	uow        domain.UnitOfWork
	projection domain.Projection
}

// NewPatch 构造 PATCH 服务
func NewPatch(uow domain.UnitOfWork, projection domain.Projection) *Patch {
	return &Patch{uow: uow, projection: projection}
}

var _ ddd.Service = (*Patch)(nil)

// Execute 按操作顺序执行
func (s *Patch) Execute(ctx context.Context, in ddd.Input) (any, error) {
	var req dto.PatchRequest
	if err := req.Parse(in.Params); err != nil {
		return nil, core.ErrBadRequest("invalid patch request", err)
	}
	if len(req.Patch) == 0 {
		return nil, core.ErrBadRequest("patch is empty", nil)
	}
	if s.uow == nil {
		return nil, core.ErrInternal("unit of work is nil", nil)
	}

	results := make([]dto.PatchResult, 0, len(req.Patch))
	err := s.uow.Within(ctx, func(repo domain.Repository) error {
		create := NewCreate(repo, s.projection)
		update := NewUpdate(repo, s.projection)
		del := NewDelete(repo, s.projection)

		for _, op := range req.Patch {
			params := op.ParamsMap()
			switch strings.ToLower(strings.TrimSpace(op.Op)) {
			case "create":
				var createReq dto.CreateRequest
				if err := createReq.Parse(params); err != nil {
					return core.ErrBadRequest("invalid create op", err)
				}
				task, err := create.Internal(ctx, createReq)
				if err != nil {
					return err
				}
				results = append(results, dto.PatchResult{Op: op.Op, Data: dto.NewTaskItem(task)})

			case "update", "patch":
				id := dto.ValueString(params["id"])
				if id == "" {
					return core.ErrBadRequest("update op requires id", nil)
				}
				var updateReq dto.UpdateRequest
				if err := updateReq.Parse(params); err != nil {
					return core.ErrBadRequest("invalid update op", err)
				}
				task, err := update.Internal(ctx, id, updateReq)
				if err != nil {
					return err
				}
				results = append(results, dto.PatchResult{Op: op.Op, Data: dto.NewTaskItem(task)})

			case "delete", "remove":
				id := dto.ValueString(params["id"])
				if id == "" {
					return core.ErrBadRequest("delete op requires id", nil)
				}
				if err := del.Internal(ctx, id); err != nil {
					return err
				}
				results = append(results, dto.PatchResult{Op: op.Op, Data: dto.DeleteResponse{Id: id}})

			default:
				return core.ErrBadRequest("unsupported patch op: "+op.Op, nil)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}
