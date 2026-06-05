# Intelligent Talent Matching API

A containerized full-stack web application for job searching and talent matching with AI-powered semantic search, fuzzy title search, and geolocation-based job discovery.

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Frontend** | React + Vite + TypeScript (served via Nginx) |
| **Backend** | Go (Golang), Gin framework, oapi-codegen |
| **Database** | PostgreSQL 16 + pgvector + pg_trgm + earthdistance |
| **Geocoding** | Geoapify API |
| **AI Embeddings** | Local LLM server (LM Studio) |
| **Reverse Proxy** | Nginx (alpine) |
| **Containerization** | Docker & Docker Compose |
| **CI/CD** | GitHub Actions |

---

## Prerequisites

Only one tool is needed on your host machine:

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (or Docker Engine + Docker Compose)

*(You do not strictly need Node.js or Go installed on your host — they run inside containers!)*

---

## Getting Started

### 1. Initialize the Go Live-Reloader (first time only)

The backend uses `air` for hot-reloading. If `backend/.air.toml` doesn't exist yet, generate it:

```bash
cd backend && go run github.com/air-verse/air init && cd ..
```

*(If you don't have Go locally, just create an empty `backend/.air.toml` — Air will use defaults.)*

### 2. Start the Application

```bash
docker compose up --build
```

- `--build` ensures images are built fresh.
- Append `-d` to run in the background: `docker compose up --build -d`.

### 3. Access the App

| Service | URL |
| :--- | :--- |
| **Frontend (App)** | [http://localhost:8000](http://localhost:8000) |
| **Backend (API)** | [http://localhost:8000/api](http://localhost:8000/api) |

Nginx handles routing everything on port 8000.

---

## Project Structure

```
.
├── .github/workflows/      # CI/CD pipelines
├── backend/                # Go API server
│   └── internal/
│       ├── api/            # OpenAPI-generated code (oapi-codegen)
│       ├── auth/           # JWT authentication & middleware
│       ├── db/             # Database connection pool
│       ├── embedding/      # AI embedding client
│       ├── geocoding/      # Geoapify client
│       ├── handlers/       # HTTP handler implementations
│       ├── httputil/       # Response helpers
│       └── store/          # Database query layer
├── db/
│   ├── init/               # Schema & seed SQL (01-schema, 02-seed, 03-sessions)
│   └── scripts/            # Utility scripts for seed data generation
├── frontend/
│   ├── dist/               # Pre-built static assets (served by Nginx)
│   ├── Dockerfile.dev      # Dev container with Vite HMR
│   └── vite.config.ts      # Vite configuration
├── mock-generator/         # Python script for synthetic job data
├── nginx/
│   └── nginx.conf          # Reverse proxy configuration
├── docker-compose.yml      # Service orchestration
├── swagger.yaml            # OpenAPI 3.0.3 specification
└── .env                    # Environment variables (API keys, secrets, DB URL)
```

---

## Development Workflow

### Frontend (React + Vite with HMR)

Edit files in `frontend/src/`. Vite pushes updates to your browser instantly via WebSockets (proxied through Nginx).

### Backend (Go with Air live-reload)

Edit any `.go` file in `backend/`. Air detects saves, recompiles, and restarts the Go server automatically.

### Port Mapping Reference

| Service | Container Port | Host Port | Notes |
| :--- | :--- | :--- | :--- |
| **Nginx** | 80 | `8000` | Main entry point |
| **Frontend (Vite)** | 5173 | `5173` | Dev server with HMR |
| **Backend (Go)** | 8080 | *(internal)* | Via Nginx at `/api/` |
| **Postgres** | 5432 | `5432` | DB with pgvector |

---

## Database

### Connection Details

Connect GUI tools (DBeaver, pgAdmin, TablePlus):

| Field | Value |
| :--- | :--- |
| **Host** | `localhost` |
| **Port** | `5432` |
| **Database** | `myapp` |
| **User** | `user` |
| **Password** | `password` |

### Auto-Initialization

The database initializes with extensions (`pgvector`, `pg_trgm`, `cube`, `earthdistance`), schema, and seed data automatically when first created.

### Reset / Re-seed

The init scripts in `db/init/` only run if the database volume is empty. To re-run them:

```bash
docker compose down -v    # Wipes volumes
docker compose up -d      # Triggers fresh init
```

---

## API Documentation

The API is defined in [`swagger.yaml`](swagger.yaml) (OpenAPI 3.0.3). A hosted Swagger UI is automatically deployed to GitHub Pages on pushes to `main` that change `swagger.yaml`.

Go server stubs are generated from `swagger.yaml` using `oapi-codegen`:

```bash
cd backend && go generate ./...
```

---

## Testing

Backend handler tests are run via GitHub Actions on every push/PR touching `backend/**/*.go`:

```bash
cd backend && go test -v ./internal/handlers
```

---

## Mock Data Generation

Synthetic job listings can be generated using the Python script in `mock-generator/`:

```bash
cd mock-generator && pip install faker && python fetch_jobs.py
```

Output is written to `mock-generator/output.json`.

---

## Troubleshooting

- **Frontend isn't hot-reloading:** Ensure `CHOKIDAR_USEPOLLING=true` is in your Docker Compose file and `vite.config.ts` includes `server: { watch: { usePolling: true } }`. Required for Docker on Windows/WSL or macOS.
- **Backend says `command not found: air`:** Ensure the Go Dockerfile runs `go install github.com/air-verse/air@latest` and `$GOPATH/bin` is in the container's `PATH` (standard in Go images).
- **Changes to `nginx.conf` aren't showing up:** Restart the Nginx container: `docker compose restart nginx`.
