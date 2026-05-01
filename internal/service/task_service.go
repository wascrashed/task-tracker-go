package service

import (
	"context"
	"errors"
	"strings"

	"github.com/wascrashed/task-tracker-go/internal/model"
)

type TaskRepository interface {
	List(ctx context.Context, f model.TaskFilter) ([]model.Task, int, error)
	Create(ctx context.Context, title string) (model.Task, error)
	Get(ctx context.Context, id int) (model.Task, error)
	Update(ctx context.Context, u model.TaskUpdate) (model.Task, error)
	Delete(ctx context.Context, id int) error
}

type TaskService struct {
	repo TaskRepository
}

var ErrInvalidTitle = errors.New("title must not be empty")
var ErrNoFieldsToUpdate = errors.New("at least one field must be provided for update")

func NewTaskService(r TaskRepository) *TaskService {
	return &TaskService{repo: r}
}

func (s *TaskService) ListTasks(ctx context.Context, f model.TaskFilter) (model.TaskPage, error) {
	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	f.Search = strings.TrimSpace(f.Search)

	items, total, err := s.repo.List(ctx, f)
	if err != nil {
		return model.TaskPage{}, err
	}

	return model.TaskPage{
		Items:  items,
		Limit:  f.Limit,
		Offset: f.Offset,
		Total:  total,
	}, nil
}

func (s *TaskService) CreateTask(ctx context.Context, title string) (model.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return model.Task{}, ErrInvalidTitle
	}

	return s.repo.Create(ctx, title)
}

func (s *TaskService) GetTask(ctx context.Context, id int) (model.Task, error) {
	return s.repo.Get(ctx, id)
}

func (s *TaskService) UpdateTask(ctx context.Context, u model.TaskUpdate) (model.Task, error) {
	if u.Title == nil && u.Done == nil {
		return model.Task{}, ErrNoFieldsToUpdate
	}

	if u.Title != nil {
		trimmed := strings.TrimSpace(*u.Title)
		if trimmed == "" {
			return model.Task{}, ErrInvalidTitle
		}
		u.Title = &trimmed
	}

	return s.repo.Update(ctx, u)
}

func (s *TaskService) DeleteTask(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
