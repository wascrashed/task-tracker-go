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

### List Tasks

- `GET /tasks`

### Get Task by ID

- `GET /tasks/{id}`

### Update Task

- `PUT /tasks/{id}`
- Body:

```json
{
  "title": "Learn Go basics deeply",
  "done": true
}
```

### Delete Task

- `DELETE /tasks/{id}`

## Migration Files

- Up: `migrations/20260426230323_create_tasks_table.up.sql`
- Down: `migrations/20260426230323_create_tasks_table.down.sql`
- Seed: `migrations/seeds/001_tasks_seed.sql`

## Notes

- `title` is validated in service layer (must not be empty).
- API returns JSON responses for both success and errors.
- Database connection is initialized on app startup and closed on shutdown.
- Test fixtures are available in `internal/model/factory`.
