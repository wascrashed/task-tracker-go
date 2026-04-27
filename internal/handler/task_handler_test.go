package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wascrashed/task-tracker-go/internal/model"
	"github.com/wascrashed/task-tracker-go/internal/model/factory"
	"github.com/wascrashed/task-tracker-go/internal/repository"
)

type mockTaskService struct {
	listResult []model.Task
	getErr     error
}

func (m *mockTaskService) ListTasks(ctx context.Context) ([]model.Task, error) {
	return m.listResult, nil
}

func (m *mockTaskService) CreateTask(ctx context.Context, title string) error {
	return nil
}

func (m *mockTaskService) GetTask(ctx context.Context, id int) (model.Task, error) {
	if m.getErr != nil {
		return model.Task{}, m.getErr
	}
	return factory.NewTask(id, "demo", false), nil
}

func (m *mockTaskService) UpdateTask(ctx context.Context, id int, title string, done bool) error {
	return nil
}

func (m *mockTaskService) DeleteTask(ctx context.Context, id int) error {
	return nil
}

func TestCreateTask_InvalidJSON(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{})

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader("{invalid"))
	rr := httptest.NewRecorder()

	h.CreateTask(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{getErr: repository.ErrTaskNotFound})

	req := httptest.NewRequest(http.MethodGet, "/tasks/42", nil)
	rr := httptest.NewRecorder()

	h.GetTask(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestListTasks_OK(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{
		listResult: factory.NewTaskList(2),
	})

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rr := httptest.NewRecorder()

	h.ListTasks(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json content type, got %s", ct)
	}
}

func TestGetTask_InvalidPath(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{getErr: errors.New("should not be called")})

	req := httptest.NewRequest(http.MethodGet, "/tasks/1/extra", nil)
	rr := httptest.NewRecorder()

	h.GetTask(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}
