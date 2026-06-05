# Intelligent Talent Matching API

**Hosted API:** [https://tristenhousden.github.io/job-seeker-website/](https://tristenhousden.github.io/job-seeker-website/)

## Developers

| Name | Student Number |
| :--- | :--- |
| Tristen Housden | 8659965 |
| Tyler Ware | 8781047 |
| Huy Hoang Mai | 8258562 |
| Kevin Phan | 8679721 |
| James Blackley | 8772824 |

---

A containerized full-stack web application for job searching and talent matching with AI-powered semantic search, fuzzy title search, and geolocation-based job discovery.

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Frontend** | HTML, CSS, JavaScript (served statically by Nginx) |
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

*(You do not strictly need Go installed on your host — it runs inside a container!)*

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
│   └── dist/               # Static HTML/CSS/JS assets (served by Nginx)
├── mock-generator/         # Python script for synthetic job data
├── nginx/
│   └── nginx.conf          # Reverse proxy configuration
├── docker-compose.yml      # Service orchestration
├── swagger.yaml            # OpenAPI 3.0.3 specification
└── .env                    # Environment variables (API keys, secrets, DB URL)
```

---

## Development Workflow

### Frontend (Static HTML/CSS/JS)

Edit files in `frontend/dist/` and refresh your browser. Nginx serves the static assets directly.

### Backend (Go with Air live-reload)

Edit any `.go` file in `backend/`. Air detects saves, recompiles, and restarts the Go server automatically.

### Port Mapping Reference

| Service | Container Port | Host Port | Notes |
| :--- | :--- | :--- | :--- |
| **Nginx** | 80 | `8000` | Main entry point |
| **Frontend** | — | — | Served directly by Nginx from `frontend/dist/` |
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

Synthetic job listings can be generated and seeded into Postgres from `mock-generator/`:

```bash
cd mock-generator
pip install -r requirements.txt
python fetch_jobs.py    # writes output.json
python seed_jobs.py       # imports employers + jobs into the database
```

Use `python seed_jobs.py --reset` to remove prior mock employer accounts before re-importing. Mock logins use `employer-<company-slug>@mock.job-seeker.test` with password `MockSeed123!` (see `mock-generator/README.md`).

---

## Troubleshooting

- **Backend says `command not found: air`:** Ensure the Go Dockerfile runs `go install github.com/air-verse/air@latest` and `$GOPATH/bin` is in the container's `PATH` (standard in Go images).
- **Changes to `nginx.conf` aren't showing up:** Restart the Nginx container: `docker compose restart nginx`.
