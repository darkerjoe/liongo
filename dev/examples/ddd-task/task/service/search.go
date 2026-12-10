package service

import (
	"context"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/ddd/search"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
)

var taskSearchSchema = search.Schema{
	"id":    {Column: "id", Type: search.String, Ops: []string{"eq", "ne", "in"}},
	"title": {Column: "title", Type: search.String, Ops: []string{"eq", "ne", "in", "like", "left_like", "right_like", "between"}},
	"status": {
		Column: "status", Type: search.String, Ops: []string{"eq", "ne", "in"},
	},
	"created_at": {Column: "created_at", Type: search.Time, Ops: []string{"between", "gte", "lte", "gt", "lt"}},
	"updated_at": {Column: "updated_at", Type: search.Time, Ops: []string{"between", "gte", "lte", "gt", "lt"}},
	"version":    {Column: "version", Type: search.Int, Ops: []string{"eq", "gt", "gte", "lt", "lte", "between"}},
}

// Search 搜索任务用例
type Search struct {
	repo domain.Repository
}

// NewSearch 构造用例服务
func NewSearch(repo domain.Repository) *Search {
	return &Search{repo: repo}
}

var _ ddd.Service = (*Search)(nil)

// Execute 执行搜索
func (s *Search) Execute(ctx context.Context, in ddd.Input) (any, error) {
	var req dto.SearchRequest
	if err := req.Parse(in.Params); err != nil {
		return nil, core.ErrBadRequest("invalid search request", err)
	}
	query, err := search.NewBuilder().Build(taskSearchSchema, req.Request)
	if err != nil {
		return nil, core.ErrBadRequest("invalid search condition", err)
	}
	result, err := s.repo.Search(ctx, query)
	if err != nil {
		return nil, core.ErrInternal("search task failed", err)
	}
	items := make([]*dto.TaskItem, 0, len(result.Items))
	for _, task := range result.Items {
		items = append(items, dto.NewTaskItem(task))
	}
	return ddd.Page{Items: items, Total: result.Total, Page: query.Page, Size: query.Size}, nil
}
