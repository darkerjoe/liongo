package service_test

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/ddd"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/domain"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service"
	"github.com/darkerjoe/liongo/examples/ddd-task/task/service/dto"
)

func existingTask(t *testing.T) (*domain.Task, *fakeRepository) {
	t.Helper()
	task, err := domain.NewTask("original", "todo")
	if err != nil {
		t.Fatal(err)
	}
	task.ClearEvents()
	repo := &fakeRepository{found: task}
	return task, repo
}

func TestUpdateSuccess(t *testing.T) {
	task, repo := existingTask(t)
	publisher := &fakePublisher{}
	update := service.NewUpdate(repo, publisher, &fakeProjection{})

	title := "updated"
	status := "done"
	result, err := update.Execute(context.Background(), ddd.Input{
		Args:   []string{task.Id},
		Params: map[string]any{"title": title, "status": status},
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.updated == nil || task.Title != "updated" || task.Status != "done" {
		t.Fatalf("task = %+v", task)
	}
	if len(publisher.published) != 1 || len(publisher.published[0].GetEvents()) != 0 {
		t.Fatalf("publish = %+v", publisher.published)
	}
	item, ok := result.(*dto.TaskItem)
	if !ok || item.Title != "updated" {
		t.Fatalf("result = %#v", result)
	}
}

func TestDeleteSuccess(t *testing.T) {
	task, repo := existingTask(t)
	publisher := &fakePublisher{}
	del := service.NewDelete(repo, publisher)

	result, err := del.Execute(context.Background(), ddd.Input{Args: []string{task.Id}})
	if err != nil {
		t.Fatal(err)
	}
	if repo.deleted != task.Id {
		t.Fatalf("deleted = %q", repo.deleted)
	}
	if len(publisher.published) != 1 {
		t.Fatalf("published = %d", len(publisher.published))
	}
	if _, ok := result.(dto.DeleteResponse); !ok {
		t.Fatalf("result = %#v", result)
	}
}

func TestSearchSuccess(t *testing.T) {
	task, repo := existingTask(t)
	repo.search = domain.SearchResult{Items: []*domain.Task{task}, Total: 1}
	searchSvc := service.NewSearch(repo)

	result, err := searchSvc.Execute(context.Background(), ddd.Input{Params: map[string]any{
		"where": `[{"field":"status","op":"eq","value":"todo"}]`,
		"page":  1,
		"size":  10,
	}})
	if err != nil {
		t.Fatal(err)
	}
	page, ok := result.(ddd.Page)
	if !ok || page.Total != 1 || page.Page != 1 || page.Size != 10 {
		t.Fatalf("result = %#v", result)
	}
	items, ok := page.Items.([]*dto.TaskItem)
	if !ok || len(items) != 1 {
		t.Fatalf("items = %#v", page.Items)
	}
}

func TestPatchUpdate(t *testing.T) {
	task, repo := existingTask(t)
	publisher := &fakePublisher{}
	projection := &fakeProjection{}
	create := service.NewCreate(repo, publisher, projection)
	update := service.NewUpdate(repo, publisher, projection)
	del := service.NewDelete(repo, publisher)
	patch := service.NewPatch(create, update, del)

	result, err := patch.Execute(context.Background(), ddd.Input{Params: map[string]any{
		"patch": `[{"op":"update","params":{"id":"` + task.Id + `","title":"patched"}}]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	results, ok := result.([]dto.PatchResult)
	if !ok || len(results) != 1 || results[0].Op != "update" {
		t.Fatalf("result = %#v", result)
	}
	item, ok := results[0].Data.(*dto.TaskItem)
	if !ok || item.Title != "patched" {
		t.Fatalf("item = %#v", results[0].Data)
	}
}
