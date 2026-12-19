# Personal Bookmark Manager API

A lightweight REST API for saving, tagging, filtering, and deleting personal bookmarks, built with Go's standard library (`net/http`), structured logging (`log/slog`), and interactive Swagger UI documentation.

## Features

- **Pure Standard Library Routing:** Uses Go's `net/http.ServeMux` with method-based routing and path parameters.
- **Thread-Safe In-Memory Store:** Guards concurrent map access using `sync.Mutex` and defensive slice copying.
- **Structured Logging Middleware:** Logs every request's method, path, status code, and latency using `log/slog` (`INFO` for `2xx/3xx`, `ERROR` for `4xx/5xx`).
- **Interactive API Docs:** Built-in Swagger UI powered by `swaggo/swag` and `swaggo/http-swagger`.
- **Reproducible Tooling:** Managed Go version, environment variables, and dev tasks via `mise.toml`.

## Project Structure

```text
bookmark-api/
├── cmd/
│   └── api/
│       └── main.go              # Entrypoint: wires store, routes, middleware, and server
├── docs/                        # Auto-generated Swagger/OpenAPI specifications
├── internal/
│   ├── bookmark/
│   │   └── store.go             # Bookmark model and thread-safe in-memory store
│   └── httpapi/
│       ├── handlers.go          # HTTP handlers and JSON helpers
│       └── middleware.go        # Structured request logging middleware
├── .gitignore
├── go.mod
├── go.sum
└── mise.toml
```

## Prerequisites

- [mise](https://mise.jdx.dev/) (recommended — automatically installs the pinned Go version and runs tasks)
- *Or* Go installed manually

## Getting Started

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd bookmark-api
   ```

2. **Install the toolchain**
   ```bash
   mise trust
   mise install
   ```

3. **Run the server**
   ```bash
   mise run dev
   ```
   *(Without `mise`: `go run ./cmd/api`)*

The server starts on `http://localhost:8080` by default. You can override the port via the `PORT` environment variable.

## API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Health check (`{"status":"ok"}`) |
| `POST` | `/bookmarks` | Create a new bookmark |
| `GET` | `/bookmarks` | List all bookmarks (supports `?tag=<name>`) |
| `GET` | `/bookmarks/{id}` | Get a single bookmark by ID |
| `DELETE` | `/bookmarks/{id}` | Delete a bookmark by ID |
| `GET` | `/swagger/index.html` | Interactive Swagger UI |

## Example Requests

**Create a bookmark**
```bash
curl -i -X POST http://localhost:8080/bookmarks \
  -H "Content-Type: application/json" \
  -d '{"url":"[https://go.dev](https://go.dev)","title":"Go Official Site","tags":["Go","Docs"]}'
```

**List bookmarks filtered by tag**
```bash
curl -i "http://localhost:8080/bookmarks?tag=go"
```

**Get a bookmark by ID**
```bash
curl -i http://localhost:8080/bookmarks/1
```

**Delete a bookmark**
```bash
curl -i -X DELETE http://localhost:8080/bookmarks/1
```

## Available `mise` Tasks

| Command | Description |
| :--- | :--- |
| `mise run dev` | Start the API server |
| `mise run test` | Run all tests |
| `mise run swagger` | Regenerate Swagger docs after editing handler annotations |