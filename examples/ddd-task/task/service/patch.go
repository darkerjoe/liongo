package service

import (
	"context"
	"errors"
	"strings"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/ddd/event"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service/dto"
)

// Patch PATCH 用例: 所有操作在同一事务内执行, 提交后统一发布事件
type Patch struct {
	uow        domain.UnitOfWork
	publisher  dddmodel.Publisher
	projection domain.Projection
}

// NewPatch 构造 PATCH 服务
func NewPatch(uow domain.UnitOfWork, publisher dddmodel.Publisher, projection domain.Projection) *Patch {
	return &Patch{uow: uow, publisher: publisher, projection: projection}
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

	buffer := &bufferedPublisher{}
	results := make([]dto.PatchResult, 0, len(req.Patch))
	err := s.uow.Within(ctx, func(repo domain.Repository) error {
		create := NewCreate(repo, buffer, s.projection)
		update := NewUpdate(repo, buffer, s.projection)
		del := NewDelete(repo, buffer, s.projection)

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

	if s.publisher != nil && len(buffer.items) > 0 {
		var errs []error
		for i, entity := range buffer.items {
			replay := eventReplay{Entity: entity, events: buffer.events[i]}
			errs = append(errs, s.publisher.Publish(replay)...)
		}
		if len(errs) > 0 {
			return nil, core.ErrInternal("publish patch events failed", errors.Join(errs...))
		}
	}
	return results, nil
}

// bufferedPublisher 事务内暂存事件, 提交后统一发布
type bufferedPublisher struct {
	items  []dddmodel.Entity
	events [][]event.Event
}

func (p *bufferedPublisher) Publish(entity dddmodel.Entity) []error {
	events := entity.GetEvents()
	if len(events) == 0 {
		return nil
	}
	p.items = append(p.items, entity)
	p.events = append(p.events, append([]event.Event(nil), events...))
	return nil
}

// eventReplay 携带已记录事件的重放实体
type eventReplay struct {
	dddmodel.Entity
	events []event.Event
}

func (e eventReplay) GetEvents() []event.Event { return e.events }
