# job-seeker-website

# Fullstack App: React/Vite, Go, Postgres (pgvector), Redis & Nginx

This project is a containerized full-stack web application. It is set up for a seamless local development experience with **Hot Module Replacement (HMR)** for the frontend and **live-reloading** for the Go backend.

## Tech Stack
*   **Frontend:** React, Vite, TypeScript/JavaScript
*   **Backend:** Go (Golang)
*   **Database:** PostgreSQL with `pgvector` extension for semantic search of jobs, and `pg_trgm` for fuzzy name searching
*   **Cache:** Redis for fast vector lookup, and jwt
*   **Reverse Proxy:** Nginx
*   **Infrastructure:** Docker & Docker Compose

---

## Prerequisites
You only need one tool installed on your machine to run this entire stack:
*   [Docker Desktop](https://www.docker.com/products/docker-desktop/) (or Docker Engine + Docker Compose)

*(You do not strictly need Node.js or Go installed on your host machine, as they run inside the Docker containers!)*

---

## Getting Started

### 1. Initialize the Go Live-Reloader (First time only)
The backend uses `air` to watch for file changes and rebuild the Go app. If you don't already have an `.air.toml` file in your `backend/` directory, you need to generate one. 

If you have Go installed locally, run:
```bash
cd backend
go run github.com/air-verse/air init
cd ..
```
*(If you don't have Go installed, create a blank `.air.toml` file in the `backend/` folder and Air will use its default settings).*

### 2. Start the Application
From the root of the project, run:
```bash
docker-compose up --build
```

or for now, since frontend doesn't exist, run:
```bash
docker compose up postgres redis backend nginx --no-deps --build
```

*   The `--build` flag ensures your frontend and backend Docker images are built fresh.
*   To run in the background, append `-d` (e.g., `docker-compose up --build -d`).

### 3. Access the App
Once the containers are running, Nginx handles routing everything on port 8000.
*   **Frontend (App):** [http://localhost:8000](http://localhost:8000)
*   **Backend (API):** [http://localhost:8000/api](http://localhost/api:8000) (Routes to Go)

---

## Development Workflow

This setup is optimized for developer experience:

*   **Frontend Updates:** Edit any file in `./frontend/src`. Vite will instantly push the updates to your browser via WebSockets (proxied perfectly through Nginx).
*   **Backend Updates:** Edit any `.go` file in `./backend`. The `air` tool will automatically detect the save, recompile, and restart the Go server within milliseconds.

---

## Database & Seeding (pgvector)

The Postgres database automatically initializes with the extensions and your dummy data when it is created for the very first time.

### Connection Details
You can connect your local GUI tools (DBeaver, pgAdmin, TablePlus) using:
*   **Host:** `localhost`
*   **Port:** `5432`
*   **Database:** `myapp`
*   **User:** `user`
*   **Password:** `password`

### How to Reset / Re-seed the Database
The initialization scripts in `./db/init/` **only run if the database is completely empty**. If you change your schema or seed files and want to run them again, you must wipe the Docker database volume:

```bash
# 1. Stop containers AND wipe named volumes (-v)
docker-compose down -v

# 2. Start back up (This triggers the fresh DB init scripts)
docker-compose up -d
```

---

## Port Mapping Reference

If you need to bypass Nginx or connect to a service directly, here are the exposed ports:

| Service | Container Port | Localhost Port | Notes |
| :--- | :--- | :--- | :--- |
| **Nginx** | 8000 | `8000` | Main entry point |
| **Frontend** | 5173 | `5173` | Vite Dev Server |
| **Backend** | 8080 | *(Internal)* | Only accessible via `localhost/api` |
| **Postgres** | 5432 | `5432` | DB with pgvector |
| **Redis** | 6379 | `6379` | Key/Value Cache |

---

## Troubleshooting

*   **Frontend isn't hot-reloading:** 
    Ensure `CHOKIDAR_USEPOLLING=true` is in your Docker Compose file, and your `vite.config.ts` includes `server: { watch: { usePolling: true } }`. This is often required for Docker on Windows/WSL or macOS.
*   **Backend says `command not found: air`:** 
    Ensure your Go Dockerfile successfully ran `go install github.com/air-verse/air@latest` and that your `$GOPATH/bin` is in the container's path (standard in Go images).
*   **Changes to `nginx.conf` aren't showing up:**
    Restart the Nginx container specifically: `docker-compose restart nginx`.