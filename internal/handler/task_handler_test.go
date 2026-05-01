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
	"github.com/wascrashed/task-tracker-go/internal/service"
)

type mockTaskService struct {
	listResult []model.Task
	listPage   model.TaskPage
	listErr    error
	createErr  error
	getErr     error
	updateErr  error
	deleteErr  error
}

func (m *mockTaskService) ListTasks(ctx context.Context, f model.TaskFilter) (model.TaskPage, error) {
	_ = f
	if len(m.listPage.Items) == 0 && m.listPage.Limit == 0 && m.listPage.Offset == 0 && m.listPage.Total == 0 {
		m.listPage = model.TaskPage{
			Items:  m.listResult,
			Limit:  20,
			Offset: 0,
			Total:  len(m.listResult),
		}
	}
	return m.listPage, m.listErr
}

func (m *mockTaskService) CreateTask(ctx context.Context, title string) (model.Task, error) {
	_ = ctx
	_ = title
	if m.createErr != nil {
		return model.Task{}, m.createErr
	}
	return factory.NewTask(1, "created", false), nil
}

func (m *mockTaskService) GetTask(ctx context.Context, id int) (model.Task, error) {
	if m.getErr != nil {
		return model.Task{}, m.getErr
	}
	return factory.NewTask(id, "demo", false), nil
}

func (m *mockTaskService) UpdateTask(ctx context.Context, u model.TaskUpdate) (model.Task, error) {
	_ = ctx
	_ = u
	if m.updateErr != nil {
		return model.Task{}, m.updateErr
	}
	return factory.NewTask(1, "updated", true), nil
}

func (m *mockTaskService) DeleteTask(ctx context.Context, id int) error {
	_ = ctx
	_ = id
	return m.deleteErr
}

func TestCreateTask_InvalidJSON(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{})

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader("{invalid"))
	rr := httptest.NewRecorder()

	h.CreateTask(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCreateTask_UnknownField(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{})

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"x","extra":1}`))
	rr := httptest.NewRecorder()

	h.CreateTask(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCreateTask_TrailingJSON(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{})

	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"x"}{"title":"y"}`))
	rr := httptest.NewRecorder()

	h.CreateTask(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{getErr: repository.ErrTaskNotFound})

	req := httptest.NewRequest(http.MethodGet, "/tasks/42", nil)
	req.SetPathValue("id", "42")
	rr := httptest.NewRecorder()

	h.GetTask(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rr.Code)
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
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected application/json content type, got %s", ct)
	}
}

func TestListTasks_InvalidLimit(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{})

	req := httptest.NewRequest(http.MethodGet, "/tasks?limit=0", nil)
	rr := httptest.NewRecorder()

	h.ListTasks(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestGetTask_InvalidID(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{getErr: errors.New("should not be called")})

	req := httptest.NewRequest(http.MethodGet, "/tasks/not-a-number", nil)
	req.SetPathValue("id", "not-a-number")
	rr := httptest.NewRecorder()

	h.GetTask(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUpdateTask_NoFields(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{updateErr: service.ErrNoFieldsToUpdate})

	req := httptest.NewRequest(http.MethodPatch, "/tasks/1", strings.NewReader(`{}`))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	h.UpdateTask(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestDeleteTask_NoContent(t *testing.T) {
	h := NewTaskHandler(&mockTaskService{})

	req := httptest.NewRequest(http.MethodDelete, "/tasks/1", nil)
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()

	h.DeleteTask(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, rr.Code)
	}
}
