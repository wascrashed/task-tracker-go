APP_DB_URL ?= postgres://postgres:postgres@localhost:5432/tasks?sslmode=disable

.PHONY: run test fmt migrate-up migrate-down seed integration-test

run:
	go run ./api

test:
	go test ./...

fmt:
	gofmt -w ./api ./config ./internal

migrate-up:
	psql "$(APP_DB_URL)" -f migrations/20260426230323_create_tasks_table.up.sql
	psql "$(APP_DB_URL)" -f migrations/20260428205000_add_task_timestamps.up.sql
	psql "$(APP_DB_URL)" -f migrations/20260428212500_add_updated_at_trigger.up.sql

migrate-down:
	psql "$(APP_DB_URL)" -f migrations/20260428212500_add_updated_at_trigger.down.sql
	psql "$(APP_DB_URL)" -f migrations/20260428205000_add_task_timestamps.down.sql
	psql "$(APP_DB_URL)" -f migrations/20260426230323_create_tasks_table.down.sql

seed:
	psql "$(APP_DB_URL)" -f migrations/seeds/001_tasks_seed.sql

integration-test:
	TEST_DATABASE_URL="$(APP_DB_URL)" go test ./internal/repository -run Integration
