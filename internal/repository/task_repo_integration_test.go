package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wascrashed/task-tracker-go/internal/model"
)

func TestTaskRepository_Integration_CreateUpdateList(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set TEST_DATABASE_URL to run repository integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("create db pool: %v", err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, "TRUNCATE TABLE tasks RESTART IDENTITY"); err != nil {
		t.Fatalf("truncate tasks: %v", err)
	}

	repo := NewTaskRepository(pool)

	created, err := repo.Create(ctx, "integration task")
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if created.ID <= 0 || created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatalf("unexpected created task: %#v", created)
	}

	done := true
	updated, err := repo.Update(ctx, model.TaskUpdate{
		ID:   created.ID,
		Done: &done,
	})
	if err != nil {
		t.Fatalf("update task: %v", err)
	}
	if !updated.Done {
		t.Fatalf("expected updated task to be done=true")
	}

	list, total, err := repo.List(ctx, model.TaskFilter{
		Done:   &done,
		Limit:  10,
		Offset: 0,
	})
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 task in list, got %d", len(list))
	}
	if total != 1 {
		t.Fatalf("expected total=1, got %d", total)
	}
	if list[0].ID != created.ID {
		t.Fatalf("expected listed task id=%d, got %d", created.ID, list[0].ID)
	}
}
