# 👤 Go Users API

A production-ready RESTful API built with **Go + Fiber + PostgreSQL + SQLC** that manages users with dynamically calculated ages.

---

## 🏗️ Tech Stack

| Layer | Technology |
|-------|-----------|
| Framework | [GoFiber v2](https://gofiber.io/) |
| Database | PostgreSQL |
| DB Access | [SQLC](https://sqlc.dev/) (generated type-safe queries) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Validation | [go-playground/validator](https://github.com/go-playground/validator) |
| Containerisation | Docker + Docker Compose |

---

## 📂 Project Structure

```
go-users-api/
├── cmd/
│   └── server/
│       └── main.go            # Entry point – wires DI, starts server
├── config/
│   └── config.go              # Env-based configuration
├── db/
│   ├── migrations/
│   │   └── 001_create_users.sql
│   ├── queries.sql            # Raw SQL queries (SQLC input)
│   ├── sqlc.yaml              # SQLC config
│   └── sqlc/                  # Generated type-safe Go DB layer
│       ├── db.go
│       ├── models.go
│       ├── querier.go
│       └── query.sql.go
├── internal/
│   ├── handler/               # HTTP handlers (Fiber controllers)
│   ├── middleware/            # RequestID, Logger, Recover
│   ├── models/                # Request/response structs + validation tags
│   ├── repository/            # Data access layer (wraps SQLC)
│   ├── routes/                # Route registration
│   ├── service/               # Business logic + age calculation
│   └── logger/                # Zap logger initialisation
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── README.md
```

---

## 🚀 Quick Start

### Option A — Docker Compose (recommended, zero dependencies)

```bash
# 1. Clone the repo
git clone https://github.com/YOUR_USERNAME/go-users-api.git
cd go-users-api

# 2. Start PostgreSQL + API in one command
docker compose up --build

# The API is now live at http://localhost:3000
```

### Option B — Run locally

**Prerequisites:** Go 1.22+, PostgreSQL 14+

```bash
# 1. Clone
git clone https://github.com/YOUR_USERNAME/go-users-api.git
cd go-users-api

# 2. Copy env file and fill in your DB credentials
cp .env.example .env
# Edit .env with your values

# 3. Create the database and run the migration
psql -U postgres -c "CREATE DATABASE usersdb;"
psql -U postgres -d usersdb -f db/migrations/001_create_users.sql

# 4. Download dependencies
go mod tidy

# 5. Run
go run ./cmd/server/main.go
```

---

## 🌐 API Reference

Base URL: `http://localhost:3000/api/v1`

### Health Check

```
GET /api/v1/health
```
```json
{ "status": "ok" }
```

---

### Create User — `POST /api/v1/users`

**Request body:**
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response `201 Created`:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

---

### Get User by ID — `GET /api/v1/users/:id`

**Response `200 OK`:**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

---

### Update User — `PUT /api/v1/users/:id`

**Request body:**
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response `200 OK`:**
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

---

### Delete User — `DELETE /api/v1/users/:id`

**Response `204 No Content`** — empty body.

---

### List Users — `GET /api/v1/users`

Supports **pagination** via query params:

| Param | Default | Description |
|-------|---------|-------------|
| `page` | `1` | Page number (1-indexed) |
| `page_size` | `20` | Items per page (max 100) |

**Example:** `GET /api/v1/users?page=1&page_size=5`

**Response `200 OK`:**
```json
{
  "data": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 35
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 5,
  "total_pages": 1
}
```

---

### Error Responses

All errors follow this envelope:

```json
{ "error": "descriptive message here" }
```

| Status | Meaning |
|--------|---------|
| `400` | Bad request / invalid ID |
| `404` | User not found |
| `422` | Validation failed (e.g. missing field, wrong date format) |
| `500` | Internal server error |

---

## 🛡️ Middleware

| Middleware | What it does |
|-----------|-------------|
| **RequestID** | Generates a UUID and attaches it as `X-Request-ID` response header |
| **Logger** | Logs method, path, status, latency, and request ID with Zap |
| **Recover** | Catches panics and returns `500` without crashing the server |

---

## 🧪 Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run only the age-calculation unit tests
go test -v ./internal/service/...

# Generate HTML coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
open coverage.html
```

---

## 🐳 Docker Reference

```bash
# Build image only
docker build -t go-users-api .

# Start everything (DB + API)
docker compose up --build

# Run in background
docker compose up -d --build

# View logs
docker compose logs -f api

# Stop and remove containers + volumes
docker compose down -v
```

---

## 🔧 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | DB username |
| `DB_PASSWORD` | `password` | DB password |
| `DB_NAME` | `usersdb` | Database name |
| `DB_SSLMODE` | `disable` | SSL mode |
| `SERVER_PORT` | `3000` | HTTP port |
| `APP_ENV` | `development` | `development` = coloured logs, `production` = JSON logs |

---

## 📤 How to Push to GitHub

### Step 1 — Create a repository on GitHub

1. Go to [https://github.com/new](https://github.com/new)
2. Name it `go-users-api`
3. Leave it **empty** (no README, no .gitignore) — we already have those
4. Click **Create repository**

### Step 2 — Push from your machine

```bash
# Inside the project folder:
cd go-users-api

# Initialise git (if not already done)
git init

# Stage all files
git add .

# First commit
git commit -m "feat: initial Go Users API with Fiber, SQLC, Zap, Docker"

# Add your GitHub remote  (replace YOUR_USERNAME)
git remote add origin https://github.com/YOUR_USERNAME/go-users-api.git

# Push to main branch
git branch -M main
git push -u origin main
```

### Step 3 — Verify

Visit `https://github.com/YOUR_USERNAME/go-users-api` — all files should be visible.

---

## 🔁 SQLC Regeneration

If you modify `db/queries.sql` or the migration schema, regenerate the Go layer:

```bash
# Install sqlc (once)
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Regenerate from db/ directory
cd db && sqlc generate
```

---

## 📋 cURL Examples

```bash
# Create a user
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'

# Get user with age
curl http://localhost:3000/api/v1/users/1

# List users (page 1, 10 per page)
curl "http://localhost:3000/api/v1/users?page=1&page_size=10"

# Update user
curl -X PUT http://localhost:3000/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","dob":"1991-03-15"}'

# Delete user
curl -X DELETE http://localhost:3000/api/v1/users/1
```

---

## ✅ Feature Checklist

- [x] `POST /users` — Create user
- [x] `GET /users/:id` — Get user with dynamic age
- [x] `PUT /users/:id` — Update user
- [x] `DELETE /users/:id` — Delete user (204)
- [x] `GET /users` — List users **with pagination**
- [x] SQLC generated type-safe DB layer
- [x] `go-playground/validator` input validation
- [x] Uber Zap structured logging
- [x] Clean HTTP status codes & error envelopes
- [x] `X-Request-ID` middleware
- [x] Request duration logging middleware
- [x] Panic recovery middleware
- [x] Docker support (Dockerfile + docker-compose)
- [x] Unit tests for age calculation
- [x] `.env.example` and full README
