# go-cmd-example

A Go project demonstrating a multi-command structure with an HTTP API server and a background worker, sharing common internal packages.

## Project Structure

```
.
├── cmd/
│   ├── api/        # HTTP API server
│   └── worker/     # Background worker
├── internal/
│   ├── app/        # Core application logic
│   └── httpserver/ # HTTP server setup and routing
└── pkg/
    └── logger/     # Shared logger utility
```

## Commands

### API Server

Starts an HTTP server (default port `8000`).

```bash
go run ./cmd/api
```

Set a custom port via the `PORT` environment variable:

```bash
PORT=18080 go run ./cmd/api
```

**Endpoints:**

| Method | Path       | Description         |
| ------ | ---------- | ------------------- |
| GET    | `/`        | Hello message       |
| GET    | `/healthz` | Health check (JSON) |

Example:

```bash
curl http://localhost:8000/healthz
# {"status":"ok","time":"2026-02-25T10:00:00Z"}
```

### Worker

Starts a background worker that runs a job every 3 seconds. Gracefully shuts down on `SIGINT` or `SIGTERM`.

```bash
go run ./cmd/worker
```

## Getting Started

**Prerequisites:** Go 1.24+

```bash
# Clone the repository
git clone https://github.com/Meloyg/go-project-sample.git
cd go-project-sample

# Run the API server
go run ./cmd/api

# Or run the worker
go run ./cmd/worker
```

## Build

```bash
go build -o bin/api    ./cmd/api
go build -o bin/worker ./cmd/worker
```
