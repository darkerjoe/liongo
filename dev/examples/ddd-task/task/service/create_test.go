package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/ddd/event"
	"github.com/darkerjoe/liongo/ddd/search"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service"
	"github.com/darkerjoe/liongo/dev/examples/ddd-task/task/service/dto"
)

type fakeRepository struct {
	saved      *domain.Task
	updated    *domain.Task
	deleted    string
	found      *domain.Task
	projection domain.Projection
	search     domain.SearchResult
	events     []event.Event
	err        error
}

func (r *fakeRepository) Find(_ context.Context, _ string) (*domain.Task, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.found == nil {
		return nil, core.ErrNotFound("task not found", nil)
	}
	return r.found, nil
}

func (r *fakeRepository) FindDeleted(_ context.Context, _ string) (*domain.Task, error) {
	return r.Find(context.Background(), "")
}

func (r *fakeRepository) Save(_ context.Context, task *domain.Task, projection domain.Projection, events []event.Event) error {
	r.saved = task
	r.projection = projection
	r.events = append(r.events, events...)
	if r.err != nil {
		return r.err
	}
	if projection != nil {
		return projection.Project(task)
	}
	return nil
}

func (r *fakeRepository) Update(_ context.Context, task *domain.Task, projection domain.Projection, events []event.Event) error {
	r.updated = task
	r.events = append(r.events, events...)
	if r.err != nil {
		return r.err
	}
	if projection != nil {
		return projection.Project(task)
	}
	return nil
}

func (r *fakeRepository) Restore(_ context.Context, task *domain.Task, projection domain.Projection, events []event.Event) error {
	return r.Update(context.Background(), task, projection, events)
}

func (r *fakeRepository) Delete(_ context.Context, id string, projection domain.Projection, events []event.Event) error {
	r.deleted = id
	r.events = append(r.events, events...)
	if r.err != nil {
		return r.err
	}
	if projection != nil {
		return projection.Remove(id)
	}
	return nil
}

func (r *fakeRepository) Search(_ context.Context, _ search.Query) (domain.SearchResult, error) {
	return r.search, r.err
}

func (r *fakeRepository) Within(ctx context.Context, fn func(domain.Repository) error) error {
	return fn(r)
}

type fakeProjection struct{ count int }

func (p *fakeProjection) Project(*domain.Task) error {
	p.count++
	return nil
}

func (p *fakeProjection) Remove(string) error {
	p.count++
	return nil
}

func TestCreateSuccess(t *testing.T) {
	repo := &fakeRepository{}
	projection := &fakeProjection{}
	serviceIns := service.NewCreate(repo, projection)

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
	if len(repo.events) != 1 || repo.events[0].GetName() != "TaskWasCreated" {
		t.Fatalf("outbox events = %+v", repo.events)
	}
	if events := repo.saved.GetEvents(); len(events) != 0 {
		t.Fatalf("落库后事件应清空: %d", len(events))
	}
	resp, ok := result.(*dto.TaskItem)
	if !ok || resp.Id == "" || resp.Title != "first task" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCreateValidation(t *testing.T) {
	repo := &fakeRepository{}
	serviceIns := service.NewCreate(repo, &fakeProjection{})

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

func TestCreateSaveFailure(t *testing.T) {
	repo := &fakeRepository{err: errors.New("db down")}
	serviceIns := service.NewCreate(repo, &fakeProjection{})

	_, err := serviceIns.Execute(context.Background(), ddd.Input{Params: map[string]any{"title": "x"}})
	if err == nil {
		t.Fatal("落库失败应报错")
	}
	if appErr, ok := core.AsAppError(err); !ok || appErr.Code != 50000 {
		t.Fatalf("err = %v", err)
	}
}
