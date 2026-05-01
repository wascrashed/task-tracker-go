package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/wascrashed/task-tracker-go/internal/handler"
	"github.com/wascrashed/task-tracker-go/internal/model"
	"github.com/wascrashed/task-tracker-go/internal/repository"
)

type inMemoryTaskService struct {
	mu     sync.Mutex
	nextID int
	tasks  map[int]model.Task
}

func newInMemoryTaskService() *inMemoryTaskService {
	return &inMemoryTaskService{
		nextID: 1,
		tasks:  make(map[int]model.Task),
	}
}

func (s *inMemoryTaskService) ListTasks(ctx context.Context, f model.TaskFilter) (model.TaskPage, error) {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	items := make([]model.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		if f.Done != nil && t.Done != *f.Done {
			continue
		}
		if f.Search != "" && !bytes.Contains(bytes.ToLower([]byte(t.Title)), bytes.ToLower([]byte(f.Search))) {
			continue
		}
		items = append(items, t)
	}

	total := len(items)
	start := f.Offset
	if start > total {
		start = total
	}
	end := start + f.Limit
	if end > total {
		end = total
	}

	return model.TaskPage{
		Items:  items[start:end],
		Limit:  f.Limit,
		Offset: f.Offset,
		Total:  total,
	}, nil
}

func (s *inMemoryTaskService) CreateTask(ctx context.Context, title string) (model.Task, error) {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	task := model.Task{
		ID:        s.nextID,
		Title:     title,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.tasks[task.ID] = task
	s.nextID++
	return task, nil
}

func (s *inMemoryTaskService) GetTask(ctx context.Context, id int) (model.Task, error) {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return model.Task{}, repository.ErrTaskNotFound
	}
	return task, nil
}

func (s *inMemoryTaskService) UpdateTask(ctx context.Context, u model.TaskUpdate) (model.Task, error) {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[u.ID]
	if !ok {
		return model.Task{}, repository.ErrTaskNotFound
	}
	if u.Title != nil {
		task.Title = *u.Title
	}
	if u.Done != nil {
		task.Done = *u.Done
	}
	task.UpdatedAt = time.Now().UTC()
	s.tasks[u.ID] = task
	return task, nil
}

func (s *inMemoryTaskService) DeleteTask(ctx context.Context, id int) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return repository.ErrTaskNotFound
	}
	delete(s.tasks, id)
	return nil
}

func TestHTTPSmoke_HappyPath(t *testing.T) {
	taskSvc := newInMemoryTaskService()
	taskHandler := handler.NewTaskHandler(taskSvc)
	server := httptest.NewServer(newHTTPHandler(taskHandler))
	defer server.Close()

	createResp, err := http.Post(server.URL+"/tasks", "application/json", bytes.NewBufferString(`{"title":"First task"}`))
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	defer createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected create status=%d got=%d", http.StatusCreated, createResp.StatusCode)
	}

	var created model.Task
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID <= 0 {
		t.Fatalf("expected created task id > 0, got %d", created.ID)
	}

	listResp, err := http.Get(server.URL + "/tasks?limit=10&offset=0")
	if err != nil {
		t.Fatalf("list request failed: %v", err)
	}
	defer listResp.Body.Close()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("expected list status=%d got=%d", http.StatusOK, listResp.StatusCode)
	}

	var page model.TaskPage
	if err := json.NewDecoder(listResp.Body).Decode(&page); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("expected one task in page, total=%d items=%d", page.Total, len(page.Items))
	}

	done := true
	patchBody, _ := json.Marshal(map[string]any{"done": done})
	patchReq, _ := http.NewRequest(http.MethodPatch, fmt.Sprintf("%s/tasks/%d", server.URL, created.ID), bytes.NewBuffer(patchBody))
	patchReq.Header.Set("Content-Type", "application/json")
	patchResp, err := http.DefaultClient.Do(patchReq)
	if err != nil {
		t.Fatalf("patch request failed: %v", err)
	}
	defer patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("expected patch status=%d got=%d", http.StatusOK, patchResp.StatusCode)
	}

	deleteReq, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/tasks/%d", server.URL, created.ID), nil)
	deleteResp, err := http.DefaultClient.Do(deleteReq)
	if err != nil {
		t.Fatalf("delete request failed: %v", err)
	}
	defer deleteResp.Body.Close()
	if deleteResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected delete status=%d got=%d", http.StatusNoContent, deleteResp.StatusCode)
	}
}
