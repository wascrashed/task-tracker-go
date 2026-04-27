package service

import (
	"context"
	"errors"
	"strings"

	"github.com/wascrashed/task-tracker-go/internal/model"
)

type TaskRepository interface {
	List(ctx context.Context) ([]model.Task, error)
	Create(ctx context.Context, title string) error
	Get(ctx context.Context, id int) (model.Task, error)
	Update(ctx context.Context, id int, title string, done bool) error
	Delete(ctx context.Context, id int) error
}

type TaskService struct {
	repo TaskRepository
}

var ErrInvalidTitle = errors.New("title must not be empty")

func NewTaskService(r TaskRepository) *TaskService {
	return &TaskService{repo: r}
}

func (s *TaskService) ListTasks(ctx context.Context) ([]model.Task, error) {
	return s.repo.List(ctx)
}

func (s *TaskService) CreateTask(ctx context.Context, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrInvalidTitle
	}

	return s.repo.Create(ctx, title)
}

func (s *TaskService) GetTask(ctx context.Context, id int) (model.Task, error) {
	return s.repo.Get(ctx, id)
}

func (s *TaskService) UpdateTask(ctx context.Context, id int, title string, done bool) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrInvalidTitle
	}

	return s.repo.Update(ctx, id, title, done)
}

func (s *TaskService) DeleteTask(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
