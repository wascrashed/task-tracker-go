package service

import (
	"context"
	"errors"
	"testing"

	"github.com/wascrashed/task-tracker-go/internal/model"
)

// mockTaskRepo implements TaskRepository for service-layer tests.
// Methods not exercised by a given test are minimal stubs.
type mockTaskRepo struct {
	createdTitle string
	createErr    error
	listFilter   model.TaskFilter
	listTotal    int
	updated      model.TaskUpdate
	updateErr    error
}

// List is unused by current tests; satisfies TaskRepository.
func (m *mockTaskRepo) List(ctx context.Context, f model.TaskFilter) ([]model.Task, int, error) {
	_ = ctx
	m.listFilter = f
	return []model.Task{}, m.listTotal, nil
}

func (m *mockTaskRepo) Create(ctx context.Context, title string) (model.Task, error) {
	_ = ctx
	m.createdTitle = title
	if m.createErr != nil {
		return model.Task{}, m.createErr
	}
	return model.Task{Title: title}, nil
}

func (m *mockTaskRepo) Get(ctx context.Context, id int) (model.Task, error) {
	_ = ctx
	_ = id
	return model.Task{}, nil
}

func (m *mockTaskRepo) Update(ctx context.Context, u model.TaskUpdate) (model.Task, error) {
	_ = ctx
	m.updated = u
	if m.updateErr != nil {
		return model.Task{}, m.updateErr
	}
	return model.Task{ID: u.ID}, nil
}

func (m *mockTaskRepo) Delete(ctx context.Context, id int) error {
	_ = ctx
	_ = id
	return nil
}

func TestCreateTask_ValidTitle(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	_, err := svc.CreateTask(context.Background(), "  write tests  ")
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if repo.createdTitle != "write tests" {
		t.Errorf("expected trimmed title, got %q", repo.createdTitle)
	}
}

func TestCreateTask_EmptyTitle(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	_, err := svc.CreateTask(context.Background(), "   ")
	if !errors.Is(err, ErrInvalidTitle) {
		t.Errorf("expected ErrInvalidTitle, got %v", err)
	}
}

func TestUpdateTask_TrimmedTitle(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	title := "  cleaned title  "
	done := true
	_, err := svc.UpdateTask(context.Background(), model.TaskUpdate{
		ID:    10,
		Title: &title,
		Done:  &done,
	})

	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if repo.updated.Title == nil || *repo.updated.Title != "cleaned title" {
		t.Errorf("expected trimmed title, got %#v", repo.updated.Title)
	}
}

func TestUpdateTask_NoFields(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	_, err := svc.UpdateTask(context.Background(), model.TaskUpdate{ID: 7})
	if !errors.Is(err, ErrNoFieldsToUpdate) {
		t.Errorf("expected ErrNoFieldsToUpdate, got %v", err)
	}
}

func TestListTasks_DefaultPagination(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	page, err := svc.ListTasks(context.Background(), model.TaskFilter{})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if page.Limit != 20 || page.Offset != 0 {
		t.Errorf("expected page defaults limit=20 offset=0, got limit=%d offset=%d", page.Limit, page.Offset)
	}
	if repo.listFilter.Limit != 20 || repo.listFilter.Offset != 0 {
		t.Errorf("expected default pagination limit=20 offset=0, got limit=%d offset=%d", repo.listFilter.Limit, repo.listFilter.Offset)
	}
}
