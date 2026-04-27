package repository

import (
	"context"
	"errors"

	"github.com/wascrashed/task-tracker-go/config"
	"github.com/wascrashed/task-tracker-go/internal/model"
)

type TaskRepository struct{}

var ErrTaskNotFound = errors.New("task not found")

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{}
}

func (r *TaskRepository) List(ctx context.Context) ([]model.Task, error) {
	rows, err := config.DB.Query(ctx,
		"SELECT id, title, done FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task

	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *TaskRepository) Create(ctx context.Context, title string) error {
	_, err := config.DB.Exec(ctx,
		"INSERT INTO tasks (title, done) VALUES ($1, false)",
		title,
	)
	return err
}
func (r *TaskRepository) Get(ctx context.Context, id int) (model.Task, error) {
	var t model.Task

	err := config.DB.QueryRow(ctx,
		"SELECT id, title, done FROM tasks WHERE id=$1",
		id,
	).Scan(&t.ID, &t.Title, &t.Done)

	if err != nil {
		return t, ErrTaskNotFound
	}

	return t, nil
}
func (r *TaskRepository) Update(ctx context.Context, id int, title string, done bool) error {
	tag, err := config.DB.Exec(ctx,
		"UPDATE tasks SET title=$1, done=$2 WHERE id=$3",
		title, done, id,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return err
}
func (r *TaskRepository) Delete(ctx context.Context, id int) error {
	tag, err := config.DB.Exec(ctx,
		"DELETE FROM tasks WHERE id=$1",
		id,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return err
}
