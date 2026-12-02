package service_test

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	dddmodel "github.com/darkerjoe/liongo/ddd/model"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service/dto"
)

type fakeRepository struct {
	saved      *domain.Task
	projection domain.Projection
	err        error
}

func (r *fakeRepository) Save(_ context.Context, task *domain.Task, projection domain.Projection) error {
	r.saved = task
	r.projection = projection
	if projection != nil {
		return projection.Project(task)
	}
	return r.err
}

type fakePublisher struct {
	published []dddmodel.Entity
	errs      []error
}

func (p *fakePublisher) Publish(entity dddmodel.Entity) []error {
	p.published = append(p.published, entity)
	return p.errs
}

type fakeProjection struct{ count int }

func (p *fakeProjection) Project(*domain.Task) error {
	p.count++
	return nil
}

func TestCreateSuccess(t *testing.T) {
	repo := &fakeRepository{}
	publisher := &fakePublisher{}
	projection := &fakeProjection{}
	serviceIns := service.NewCreate(repo, publisher, projection)

	result, err := serviceIns.Execute(context.Background(), ddd.Input{Params: map[string]any{
		"title":  "first task",
		"status": "doing",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if repo.saved == nil || repo.saved.Title != "first task" || repo.saved.Status != "doing" {
		t.Fatalf("saved = %+v", repo.saved)
	}
	if projection.count != 1 {
		t.Fatalf("projection count = %d", projection.count)
	}
	if len(publisher.published) != 1 {
		t.Fatalf("published = %d", len(publisher.published))
	}
	if events := publisher.published[0].GetEvents(); len(events) != 0 {
		t.Fatalf("发布后事件应清空: %d", len(events))
	}
	resp, ok := result.(*dto.CreateResponse)
	if !ok || resp.Id == "" || resp.Title != "first task" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCreateValidation(t *testing.T) {
	repo := &fakeRepository{}
	serviceIns := service.NewCreate(repo, &fakePublisher{}, &fakeProjection{})

	_, err := serviceIns.Execute(context.Background(), ddd.Input{Params: map[string]any{"title": ""}})
	if err == nil {
		t.Fatal("空标题应报错")
	}
	if appErr, ok := core.AsAppError(err); !ok || appErr.Code != 40000 {
		t.Fatalf("err = %v", err)
	}
	if repo.saved != nil {
		t.Fatal("校验失败不应保存")
	}
}

func TestCreatePublishFailure(t *testing.T) {
	repo := &fakeRepository{}
	publisher := &fakePublisher{errs: []error{context.Canceled}}
	serviceIns := service.NewCreate(repo, publisher, &fakeProjection{})

	_, err := serviceIns.Execute(context.Background(), ddd.Input{Params: map[string]any{"title": "x"}})
	if err == nil {
		t.Fatal("发布失败应报错")
	}
	if appErr, ok := core.AsAppError(err); !ok || appErr.Code != 50000 {
		t.Fatalf("err = %v", err)
	}
}
