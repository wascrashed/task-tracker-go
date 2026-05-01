package factory

import (
	"fmt"
	"time"

	"github.com/wascrashed/task-tracker-go/internal/model"
)

// NewTask creates a task fixture with explicit values.
func NewTask(id int, title string, done bool) model.Task {
	now := time.Now().UTC()
	return model.Task{
		ID:        id,
		Title:     title,
		Done:      done,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewTaskList creates deterministic fixtures for tests and seeds.
func NewTaskList(count int) []model.Task {
	tasks := make([]model.Task, 0, count)
	for i := 1; i <= count; i++ {
		tasks = append(tasks, NewTask(i, fmt.Sprintf("Task %d", i), false))
	}
	return tasks
}
