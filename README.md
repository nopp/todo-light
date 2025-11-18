# TODO Light

A full-stack Go app that delivers a sleek todo list experience:

- **Backend:** Go + SQLite with a REST API for full CRUD, optional status filtering (`completed`) and free-text search (`q`) across title, details, and labels.
- **Frontend:** Embedded HTML/CSS/JS (via `//go:embed`) with a modern tabbed UI (Pending/Completed), live search box, inline editing/deleting, and label chips.
- **Idiomatic project layout:** entrypoint under `cmd/todo`, HTTP logic in `internal/server`, persistence helpers in `internal/storage`, and static assets in `cmd/todo/web`.

## Requirements

- Go 1.25+
- SQLite driver (`github.com/mattn/go-sqlite3`, already in go.mod)

## Getting Started

```bash
git clone <repo> todo-light
cd todo-light

go mod tidy
go build ./...

# host/port are configurable via env vars
HOST=127.0.0.1 PORT=8080 go run ./cmd/todo
```

Visit `http://127.0.0.1:8080` in your browser.

### Docker workflow

```bash
make dev      # builds the image and starts docker-compose
make logs     # (optional) tail container logs
make stop     # stop and remove containers/volumes
```

The compose stack exposes the app on `http://localhost:${PORT:-8080}` and keeps the SQLite database inside a named Docker volume.

## API

| Method | Path            | Description                                        |
| ------ | --------------- | -------------------------------------------------- |
| GET    | `/api/todos`    | List tasks (`completed`, `q` query params)         |
| POST   | `/api/todos`    | Create task (`title`, `details`, `labels`)         |
| GET    | `/api/todos/:id`| Fetch a specific task                              |
| PUT    | `/api/todos/:id`| Update title/details/status/labels                 |
| DELETE | `/api/todos/:id`| Delete task                                        |

## Project Layout

```
cmd/todo/         # main entrypoint + embedded web assets
internal/server/  # REST handlers and middleware
internal/storage/ # SQLite migrations/helpers
.gocache/         # local build cache (ignored)
```

## Search & Labels

- Labels are comma-separated in the form; the backend normalizes and deduplicates them.
- When the quick search (`q`) is filled, the API searches every task (title, details, labels) regardless of completion state.

## Next Ideas

- Authentication / per-user buckets.
- Tests using `net/http/httptest`.
- Deployment artifacts (Dockerfile, Makefile, CI).

Contributions welcome!
