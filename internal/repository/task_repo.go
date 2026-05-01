package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wascrashed/task-tracker-go/internal/model"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

var ErrTaskNotFound = errors.New("task not found")

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func buildTaskFilterWhereClause(f model.TaskFilter) (string, []any, int) {
	where := " WHERE 1=1"
	args := make([]any, 0, 4)
	argPos := 1

	if f.Done != nil {
		where += fmt.Sprintf(" AND done=$%d", argPos)
		args = append(args, *f.Done)
		argPos++
	}
	if f.Search != "" {
		where += fmt.Sprintf(" AND title ILIKE $%d", argPos)
		args = append(args, "%"+f.Search+"%")
		argPos++
	}

	return where, args, argPos
}

func (r *TaskRepository) List(ctx context.Context, f model.TaskFilter) ([]model.Task, int, error) {
	whereClause, args, argPos := buildTaskFilterWhereClause(f)

	var total int
	countQuery := "SELECT COUNT(*) FROM tasks" + whereClause
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tasks query: %w", err)
	}

	query := "SELECT id, title, done, created_at, updated_at FROM tasks" + whereClause
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", argPos, argPos+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list tasks query: %w", err)
	}
	defer rows.Close()

	var tasks []model.Task

	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("list tasks scan: %w", err)
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list tasks rows: %w", err)
	}

	return tasks, total, nil
}

func (r *TaskRepository) Create(ctx context.Context, title string) (model.Task, error) {
	var created model.Task
	err := r.pool.QueryRow(ctx,
		"INSERT INTO tasks (title, done) VALUES ($1, false) RETURNING id, title, done, created_at, updated_at",
		title,
	).Scan(&created.ID, &created.Title, &created.Done, &created.CreatedAt, &created.UpdatedAt)
	if err != nil {
		return model.Task{}, fmt.Errorf("create task: %w", err)
	}
	return created, nil
}

func (r *TaskRepository) Get(ctx context.Context, id int) (model.Task, error) {
	var t model.Task

	err := r.pool.QueryRow(ctx,
		"SELECT id, title, done, created_at, updated_at FROM tasks WHERE id=$1",
		id,
	).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt, &t.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return t, ErrTaskNotFound
		}
		return t, fmt.Errorf("get task: %w", err)
	}

	return t, nil
}

func (r *TaskRepository) Update(ctx context.Context, u model.TaskUpdate) (model.Task, error) {
	var updated model.Task
	setParts := make([]string, 0, 2)
	args := make([]any, 0, 3)
	argPos := 1

	if u.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title=$%d", argPos))
		args = append(args, *u.Title)
		argPos++
	}
	if u.Done != nil {
		setParts = append(setParts, fmt.Sprintf("done=$%d", argPos))
		args = append(args, *u.Done)
		argPos++
	}

	if len(setParts) == 0 {
		return updated, nil
	}

	query := fmt.Sprintf(
		"UPDATE tasks SET %s WHERE id=$%d RETURNING id, title, done, created_at, updated_at",
		strings.Join(setParts, ", "),
		argPos,
	)
	args = append(args, u.ID)

	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&updated.ID,
		&updated.Title,
		&updated.Done,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Task{}, ErrTaskNotFound
		}
		return model.Task{}, fmt.Errorf("update task: %w", err)
	}
	return updated, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx,
		"DELETE FROM tasks WHERE id=$1",
		id,
	)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return nil
}
