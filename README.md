# Task Tracker Go

Simple REST API for task management written in Go.

## Stack

- Go
- PostgreSQL
- `pgx/v5` (`pgxpool`)
- Docker Compose (for local DB)

## Project Structure

- `api` - application entrypoint and HTTP server setup
- `config` - database connection setup
- `internal/handler` - HTTP handlers
- `internal/service` - business logic
- `internal/repository` - data access layer
- `migrations` - SQL migrations (`up`/`down`)

## Run Locally

1. Start PostgreSQL:

```bash
docker compose up -d
```

2. Set database URL (PowerShell example):

```powershell
$env:DATABASE_URL="postgres://postgres:postgres@localhost:5432/tasks?sslmode=disable"
```

3. Apply migration manually (example with `psql`):

```bash
psql "postgres://postgres:postgres@localhost:5432/tasks?sslmode=disable" -f migrations/20260426230323_create_tasks_table.up.sql
psql "postgres://postgres:postgres@localhost:5432/tasks?sslmode=disable" -f migrations/20260428205000_add_task_timestamps.up.sql
psql "postgres://postgres:postgres@localhost:5432/tasks?sslmode=disable" -f migrations/20260428212500_add_updated_at_trigger.up.sql
```

4. (Optional) Apply seed data:

```bash
psql "postgres://postgres:postgres@localhost:5432/tasks?sslmode=disable" -f migrations/seeds/001_tasks_seed.sql
```

5. Run API:

```bash
go run ./api
```

Server starts at `http://localhost:8080`.

## Run With Docker (API + DB)

1. Build and start services:

```bash
docker compose up -d --build
```

2. Apply migration:

```bash
docker compose exec -T db psql -U postgres -d tasks -f /dev/stdin < migrations/20260426230323_create_tasks_table.up.sql
docker compose exec -T db psql -U postgres -d tasks -f /dev/stdin < migrations/20260428205000_add_task_timestamps.up.sql
docker compose exec -T db psql -U postgres -d tasks -f /dev/stdin < migrations/20260428212500_add_updated_at_trigger.up.sql
```

3. (Optional) Apply seed data:

```bash
docker compose exec -T db psql -U postgres -d tasks -f /dev/stdin < migrations/seeds/001_tasks_seed.sql
```

API is available at `http://localhost:8080`.

## Run Tests

```bash
go test ./...
```

## API

### Create Task

- `POST /tasks`
- Body:

```json
{
  "title": "Learn Go basics"
}
```

- Returns: created task resource (`id`, `title`, `done`, `created_at`, `updated_at`)

### List Tasks

- `GET /tasks`
- Query params:
  - `limit` (1..100, default `20`)
  - `offset` (>=0, default `0`)
  - `done` (`true` or `false`)
  - `search` (substring search by `title`)

Example:

```text
GET /tasks?done=false&search=go&limit=10&offset=0
```

- Response shape:

```json
{
  "items": [],
  "limit": 10,
  "offset": 0,
  "total": 42
}
```

### Get Task by ID

- `GET /tasks/{id}`

### Update Task (partial update)

- `PATCH /tasks/{id}` (also supports `PUT` for backward compatibility)
- Body (at least one field required):

```json
{
  "title": "Learn Go basics deeply",
  "done": true
}
```

- You can send only one field, for example:

```json
{
  "done": true
}
```

- Returns: updated task resource (`id`, `title`, `done`, `created_at`, `updated_at`)

### Delete Task

- `DELETE /tasks/{id}`
- Returns: `204 No Content`

## Migration Files

- Up: `migrations/20260426230323_create_tasks_table.up.sql`
- Down: `migrations/20260426230323_create_tasks_table.down.sql`
- Up: `migrations/20260428205000_add_task_timestamps.up.sql`
- Down: `migrations/20260428205000_add_task_timestamps.down.sql`
- Up: `migrations/20260428212500_add_updated_at_trigger.up.sql`
- Down: `migrations/20260428212500_add_updated_at_trigger.down.sql`
- Seed: `migrations/seeds/001_tasks_seed.sql`

## Notes

- `title` is validated in service layer (must not be empty).
- Update endpoint uses patch semantics: omitted fields are not overwritten.
- Error responses use a unified shape:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "title must not be empty"
  }
}
```

- API returns `X-Request-ID` header on every request for traceability.
- API returns JSON responses for both success and errors.
- Database connection is initialized on app startup and closed on shutdown.
- `updated_at` is maintained by a PostgreSQL trigger.
- Test fixtures are available in `internal/model/factory`.

## Makefile Commands

```bash
make run
make fmt
make test
make migrate-up
make seed
make integration-test
```

## CI

- GitHub Actions workflow: `.github/workflows/ci.yml`
- Checks:
  - `gofmt` formatting
  - `go test ./...`

## Integration Tests (Repository + real Postgres)

Set `TEST_DATABASE_URL` and run:

```powershell
$env:TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/tasks?sslmode=disable"
go test ./internal/repository -run Integration
```
