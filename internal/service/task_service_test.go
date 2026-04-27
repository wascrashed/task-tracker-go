package service

import (
	"context"
	"errors"
	"testing"

	"github.com/wascrashed/task-tracker-go/internal/model"
)

type mockTaskRepo struct {
	createdTitle string
	createErr    error
}

func (m *mockTaskRepo) List(ctx context.Context) ([]model.Task, error) {
	return []model.Task{}, nil
}

func (m *mockTaskRepo) Create(ctx context.Context, title string) error {
	m.createdTitle = title
	return m.createErr
}

func (m *mockTaskRepo) Get(ctx context.Context, id int) (model.Task, error) {
	return model.Task{}, nil
}

func (m *mockTaskRepo) Update(ctx context.Context, id int, title string, done bool) error {
	return nil
}

func (m *mockTaskRepo) Delete(ctx context.Context, id int) error {
	return nil
}

func TestCreateTask_ValidTitle(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	err := svc.CreateTask(context.Background(), "  write tests  ")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if repo.createdTitle != "write tests" {
		t.Fatalf("expected trimmed title, got %q", repo.createdTitle)
	}
}

func TestCreateTask_EmptyTitle(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo)

	err := svc.CreateTask(context.Background(), "   ")
	if !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got %v", err)
	}
}
