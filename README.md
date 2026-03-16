# 📋 Project Management API

A clean-architecture REST API built with **Go**, **Gin**, **SQLC**, and **PostgreSQL**.

---

## 🗂 Project Structure

```
project-management/
├── cmd/server/main.go          # Entry point
├── configs/config.go           # Config loader (.env)
├── container/container.go      # Dependency injection
├── internal/
│   ├── dto/                    # Request / Response types
│   ├── handler/                # HTTP handlers (Gin)
│   ├── middleware/             # JWT auth + role guard
│   ├── repository/             # Database layer (SQLC)
│   └── service/                # Business logic
├── platform/
│   ├── database/postgres.go    # DB connection
│   └── logger/logger.go        # Zap logger
├── pkg/
│   ├── jwt/jwt.go              # Token generation & validation
│   └── utils/password.go       # bcrypt helpers
├── db/
│   ├── migration/              # SQL migration files
│   ├── query/                  # SQLC annotated SQL
│   └── sqlc/                   # Generated Go code
├── sqlc.yaml
├── Makefile
└── .env
```

---

## ⚙️ Local Setup

### 1. Prerequisites

| Tool | Install |
|------|---------|
| Go 1.21+ | https://go.dev/dl/ |
| PostgreSQL | https://www.postgresql.org/download/ |
| golang-migrate | `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest` |
| sqlc (optional) | `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest` |

### 2. Configure `.env`

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=project_management
DB_SSLMODE=disable

SERVER_PORT=8080
JWT_SECRET=your_super_secret_jwt_key_change_in_production
JWT_EXPIRY_HOURS=24
```

### 3. Create database & run migrations

```bash
make create-db
make migrate-up
```

### 4. Start the server

```bash
make run
# or
go run ./cmd/server/main.go
```

Server starts at **http://localhost:8080**

---

## 🔐 Authentication

All protected routes require a **Bearer token** in the `Authorization` header:

```
Authorization: Bearer <your_jwt_token>
```

---

## 📡 API Endpoints & Postman JSON

### Base URL
```
http://localhost:8080
```

---

### 1. Signup (Register)

**POST** `/api/auth/signup`

```json
{
  "name": "Alice Admin",
  "email": "alice@example.com",
  "password": "secret123",
  "role": "admin"
}
```

> `role` field accepts `"admin"` or `"user"`. Defaults to `"user"` if omitted.

**Response `201 Created`:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "name": "Alice Admin",
    "email": "alice@example.com",
    "role": "admin"
  }
}
```

---

### 2. Login

**POST** `/api/auth/login`

```json
{
  "email": "alice@example.com",
  "password": "secret123"
}
```

**Response `200 OK`:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "name": "Alice Admin",
    "email": "alice@example.com",
    "role": "admin"
  }
}
```

---

### 3. Dashboard  *(requires auth)*

**GET** `/api/dashboard`

Headers:
```
Authorization: Bearer <token>
```

**Response `200 OK`:**
```json
{
  "user": {
    "id": 2,
    "name": "",
    "email": "bob@example.com",
    "role": "user"
  },
  "total_assigned": 3,
  "by_status": {
    "todo": 1,
    "in_progress": 1,
    "done": 1
  },
  "tasks": [ ... ]
}
```

---

### 4. Create Task  *(admin only)*

**POST** `/api/tasks`

Headers:
```
Authorization: Bearer <admin_token>
```

Body:
```json
{
  "title": "Design landing page",
  "description": "Create Figma mockups for the homepage",
  "priority": "high",
  "assigned_to": 2,
  "due_date": "2025-04-01T00:00:00Z"
}
```

> `priority`: `"low"` | `"medium"` | `"high"` (default `"medium"`)  
> `assigned_to`: user ID (optional)  
> `due_date`: ISO 8601 UTC (optional)

**Response `201 Created`:**
```json
{
  "id": 1,
  "title": "Design landing page",
  "description": "Create Figma mockups for the homepage",
  "status": "todo",
  "priority": "high",
  "assigned_to": 2,
  "created_by": 1,
  "due_date": "2025-04-01T00:00:00Z",
  "created_at": "2025-03-16T10:00:00Z",
  "updated_at": "2025-03-16T10:00:00Z"
}
```

---

### 5. List Tasks  *(requires auth)*

**GET** `/api/tasks`

Headers:
```
Authorization: Bearer <token>
```

> Admin gets **all tasks**. Regular users get **only their assigned tasks**.

**Response `200 OK`:**
```json
{
  "tasks": [
    {
      "id": 1,
      "title": "Design landing page",
      "description": "Create Figma mockups for the homepage",
      "status": "todo",
      "priority": "high",
      "assigned_to": 2,
      "created_by": 1,
      "due_date": "2025-04-01T00:00:00Z",
      "created_at": "2025-03-16T10:00:00Z",
      "updated_at": "2025-03-16T10:00:00Z"
    }
  ]
}
```

---

### 6. Get Task by ID  *(requires auth)*

**GET** `/api/tasks/:id`

Example: `GET /api/tasks/1`

**Response `200 OK`:**
```json
{
  "id": 1,
  "title": "Design landing page",
  "description": "Create Figma mockups for the homepage",
  "status": "todo",
  "priority": "high",
  "assigned_to": 2,
  "created_by": 1,
  "due_date": "2025-04-01T00:00:00Z",
  "created_at": "2025-03-16T10:00:00Z",
  "updated_at": "2025-03-16T10:00:00Z"
}
```

---

### 7. Update Task  *(admin or task creator)*

**PUT** `/api/tasks/:id`

Headers:
```
Authorization: Bearer <token>
```

Body:
```json
{
  "title": "Design landing page v2",
  "description": "Updated mockups with new brand colors",
  "status": "in_progress",
  "priority": "medium",
  "assigned_to": 3,
  "due_date": "2025-04-15T00:00:00Z"
}
```

> `status`: `"todo"` | `"in_progress"` | `"done"`

**Response `200 OK`:** *(updated task object)*

---

### 8. Update Task Status  *(admin or assigned user)*

**PATCH** `/api/tasks/:id/status`

Headers:
```
Authorization: Bearer <token>
```

Body:
```json
{
  "status": "done"
}
```

**Response `200 OK`:** *(updated task object)*

---

### 9. Delete Task  *(admin or task creator)*

**DELETE** `/api/tasks/:id`

Example: `DELETE /api/tasks/1`

**Response `200 OK`:**
```json
{
  "message": "task deleted successfully"
}
```

---

## 🗃 Error Responses

All errors follow the same format:

```json
{
  "error": "descriptive error message here"
}
```

| HTTP Code | Meaning |
|-----------|---------|
| 400 | Bad request / validation error |
| 401 | Missing or invalid JWT |
| 403 | Insufficient role |
| 404 | Resource not found |
| 500 | Internal server error |

---

## 🛠 Makefile Commands

```bash
make run            # Start development server
make build          # Compile binary to bin/
make tidy           # go mod tidy
make create-db      # Create postgres database
make drop-db        # Drop postgres database
make migrate-up     # Apply all migrations
make migrate-down   # Roll back all migrations
make migrate-version # Show current migration version
make sqlc-gen       # Regenerate SQLC code
```

---

## 🧱 Tech Stack

| Layer | Technology |
|-------|-----------|
| HTTP Framework | [Gin](https://github.com/gin-gonic/gin) |
| Database | PostgreSQL |
| Query Gen | [SQLC](https://sqlc.dev) |
| Migrations | [golang-migrate](https://github.com/golang-migrate/migrate) |
| Auth | JWT via [golang-jwt/jwt](https://github.com/golang-jwt/jwt) |
| Password | bcrypt via `golang.org/x/crypto` |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| Config | [godotenv](https://github.com/joho/godotenv) |
