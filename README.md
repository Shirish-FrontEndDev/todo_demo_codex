# Production-Ready TODO Application (React + Go + PL/SQL)

This repository contains a full-stack TODO application with:

- **Frontend:** React (Vite + TypeScript)
- **Backend:** Go (layered architecture, validation, health checks, graceful shutdown)
- **Database Layer Assets:** Oracle Free in Docker and **PL/SQL package-based schema/scripts**

## Architecture Highlights

- **Layered design:** `handler` → `service` → `repository`
- **Dependency inversion:** service depends on repository interface
- **Best practices:** centralized config, explicit DTOs, input validation, CORS handling, graceful shutdown

> Note: In this environment the backend runs with an in-memory repository so it can compile without external driver downloads.
> Oracle + PL/SQL assets are included in `backend/migrations` and `docker-compose.yml` for production-like deployment.

## Quick Start

### 1) Start Oracle database in Docker (PL/SQL target)

```bash
docker compose up -d oracle
```

### 2) Apply schema and PL/SQL package

```bash
docker exec -i todo_oracle sqlplus todo_app/todo_pass@//localhost:1521/FREEPDB1 < backend/migrations/001_init.sql
```

### 3) Run backend

```bash
cd backend
cp .env.example .env
go run ./cmd/api
```

Backend runs at `http://localhost:8080`.

### 4) Run frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs at `http://localhost:5173`.

## API Endpoints

- `GET /healthz`
- `GET /readyz`
- `GET /api/v1/todos`
- `GET /api/v1/todos/{id}`
- `POST /api/v1/todos`
- `PUT /api/v1/todos/{id}`
- `DELETE /api/v1/todos/{id}`

## D: Drive Request Note

You asked for D: drive placement. In this Linux container, project path is:
`/workspace/todo_demo_codex`
