package service

import (
	"context"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service/dto"
)

// Patch PATCH 用例, 复用 create/update/delete 的 Internal
type Patch struct {
	create *Create
	update *Update
	delete *Delete
}

// NewPatch 构造 PATCH 服务
func NewPatch(create *Create, update *Update, del *Delete) *Patch {
	return &Patch{create: create, update: update, delete: del}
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

	results := make([]dto.PatchResult, 0, len(req.Patch))
	for _, op := range req.Patch {
		params := op.ParamsMap()
		switch strings.ToLower(strings.TrimSpace(op.Op)) {
		case "create":
			var createReq dto.CreateRequest
			if err := createReq.Parse(params); err != nil {
				return nil, core.ErrBadRequest("invalid create op", err)
			}
			task, err := s.create.Internal(ctx, createReq)
			if err != nil {
				return nil, err
			}
			results = append(results, dto.PatchResult{Op: op.Op, Data: dto.NewTaskItem(task)})

		case "update", "patch":
			id := dto.ValueString(params["id"])
			if id == "" {
				return nil, core.ErrBadRequest("update op requires id", nil)
			}
			var updateReq dto.UpdateRequest
			if err := updateReq.Parse(params); err != nil {
				return nil, core.ErrBadRequest("invalid update op", err)
			}
			task, err := s.update.Internal(ctx, id, updateReq)
			if err != nil {
				return nil, err
			}
			results = append(results, dto.PatchResult{Op: op.Op, Data: dto.NewTaskItem(task)})

		case "delete", "remove":
			id := dto.ValueString(params["id"])
			if id == "" {
				return nil, core.ErrBadRequest("delete op requires id", nil)
			}
			if err := s.delete.Internal(ctx, id); err != nil {
				return nil, err
			}
			results = append(results, dto.PatchResult{Op: op.Op, Data: dto.DeleteResponse{Id: id}})

		default:
			return nil, core.ErrBadRequest("unsupported patch op: "+op.Op, nil)
		}
	}
	return results, nil
}
