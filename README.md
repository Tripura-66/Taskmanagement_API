# Task Management API

A clean, beginner-friendly REST API backend for managing tasks, built with **Go (Golang)**, **Gin**, **PostgreSQL**, **pgx**, and **Swagger** documentation.

---

## Features

- Complete **CRUD** operations (Create, Read All, Read One, Update, Delete)
- Real **PostgreSQL** persistence using the `pgx` connection pool (`pgxpool`)
- Automatic `tasks` table creation on startup
- Input validation and structured JSON error responses
- Interactive **Swagger UI** documentation at `/swagger/index.html`
- Environment-based configuration with `.env` support (no hardcoded secrets)
- Clean, layered project structure (`config`, `database`, `models`, `handlers`, `routes`, `docs`)

---

## Technology Stack

| Layer | Technology |
| :--- | :--- |
| Programming Language | Go (Golang) |
| Web Framework | Gin (`github.com/gin-gonic/gin`) |
| Database | PostgreSQL |
| Database Driver | pgx v5 (`github.com/jackc/pgx/v5/pgxpool`) |
| API Documentation | Swagger (`swaggo/swag`, `swaggo/gin-swagger`, `swaggo/files`) |
| Env Config | `github.com/joho/godotenv` |
| Version Control | Git & GitHub |

---

## Project Structure

```text
task-management-api/
├── main.go              # Application entry point & Swagger metadata
├── go.mod               # Go module definition & dependencies
├── go.sum               # Dependency checksums
├── .env.example         # Example environment variables (safe to commit)
├── .gitignore           # Excludes .env, passwords, and binaries from Git
├── README.md            # Project documentation
├── config/
│   └── config.go        # Loads environment variables & builds DB URL
├── database/
│   └── database.go      # PostgreSQL connection pool & table initialization
├── models/
│   └── task.go          # Task structs, status constants, validation helpers
├── handlers/
│   └── task.go          # CRUD HTTP handlers & Swagger annotations
├── routes/
│   └── routes.go        # Gin router & Swagger UI route setup
└── docs/                # Auto-generated Swagger files (docs.go, swagger.json, swagger.yaml)
```

---

## Prerequisites & Installation

Install these tools on Windows:

1. **Go (Golang)** — https://go.dev/dl/
   ```powershell
   winget install GoLang.Go
   ```
2. **PostgreSQL** — https://www.postgresql.org/download/windows/
   ```powershell
   winget install PostgreSQL.PostgreSQL
   ```
   *(Make sure PostgreSQL's `bin` folder, e.g. `C:\Program Files\PostgreSQL\19\bin`, is in your Windows `PATH`.)*
3. **Git** — https://git-scm.com/download/win
   ```powershell
   winget install Git.Git
   ```
4. **Swagger CLI (`swag`)** — https://github.com/swaggo/swag
   ```powershell
   go install github.com/swaggo/swag/cmd/swag@latest
   ```

Verify installations in a new PowerShell window:

```powershell
go version
git --version
psql --version
swag --version
```

---

## PostgreSQL Database Setup

1. Ensure the PostgreSQL Windows service is running:
   ```powershell
   Get-Service -Name "*postgres*"
   ```
2. Connect to PostgreSQL and create the `task_management` database:
   ```powershell
   psql -U postgres -h localhost -p 5432 -c "CREATE DATABASE task_management;"
   ```
3. The application automatically creates the `tasks` table on startup with this schema:

   ```sql
   CREATE TABLE IF NOT EXISTS tasks (
       id BIGSERIAL PRIMARY KEY,
       title VARCHAR(150) NOT NULL,
       description TEXT DEFAULT '',
       status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'completed')),
       created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
       updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
   );
   ```

**Allowed `status` values:** `pending`, `in_progress`, `completed`

---

## Database Connection Configuration

1. Copy `.env.example` to `.env`:
   ```powershell
   Copy-Item .env.example .env
   ```
2. Open `.env` and fill in your actual PostgreSQL password:
   ```env
   PORT=8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_actual_password
   DB_NAME=task_management
   DB_SSLMODE=disable
   ```

> **Security Note:** Never commit `.env` to Git. It is already listed in `.gitignore`.

---

## How to Run the Project

From inside the `task-management-api` folder:

```powershell
# 1. Download and tidy Go dependencies
go mod tidy

# 2. Generate/refresh Swagger documentation
swag init

# 3. Start the server
go run .
```

Once running, the server listens on `http://localhost:8080`.

- **Swagger UI:** http://localhost:8080/swagger/index.html
- **Health Check:** http://localhost:8080/health

---

## API Endpoints

| Method | Endpoint | Description | Success Status |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/tasks` | Create a new task | `201 Created` |
| `GET` | `/api/tasks` | Retrieve all tasks | `200 OK` |
| `GET` | `/api/tasks/:id` | Retrieve a single task by ID | `200 OK` |
| `PUT` | `/api/tasks/:id` | Update a task's title, description, and status | `200 OK` |
| `DELETE` | `/api/tasks/:id` | Delete a task by ID | `200 OK` |

---

## Example JSON Requests

### 1. Create a Task — `POST /api/tasks`

**Request Body:**
```json
{
  "title": "Learn Go and PostgreSQL",
  "description": "Build a Task Management REST API with Swagger docs",
  "status": "pending"
}
```
*(If `status` is omitted, it defaults to `"pending"`.)*

### 2. Update a Task — `PUT /api/tasks/1`

**Request Body:**
```json
{
  "title": "Master Go and PostgreSQL",
  "description": "Finished CRUD API and Swagger documentation",
  "status": "completed"
}
```

### 3. Delete Response — `DELETE /api/tasks/1`

```json
{
  "message": "Task deleted successfully",
  "id": 1
}
```

---

## Testing the APIs

### Option A: Swagger UI (Recommended)

1. Open http://localhost:8080/swagger/index.html in your browser.
2. Click any endpoint → **Try it out** → fill in the parameters/body → **Execute**.
3. Recommended test order:
   1. `POST /api/tasks` — create a task and note its `id`.
   2. `GET /api/tasks` — verify the task appears in the list.
   3. `GET /api/tasks/{id}` — fetch that single task.
   4. `PUT /api/tasks/{id}` — update its title, description, and status.
   5. `DELETE /api/tasks/{id}` — delete the task.
   6. `GET /api/tasks` — verify it has been removed.

### Option B: PowerShell (`Invoke-RestMethod`)

```powershell
# Create
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/tasks" `
  -ContentType "application/json" `
  -Body '{"title":"Test Task","description":"Testing API","status":"pending"}'

# Get all
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/tasks"

# Get by ID
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/api/tasks/1"

# Update
Invoke-RestMethod -Method Put -Uri "http://localhost:8080/api/tasks/1" `
  -ContentType "application/json" `
  -Body '{"title":"Updated Task","description":"Updated details","status":"in_progress"}'

# Delete
Invoke-RestMethod -Method Delete -Uri "http://localhost:8080/api/tasks/1"
```

---

## Submission Screenshots Checklist

1. **Swagger UI overview** showing all five `/api/tasks` endpoints.
2. **Successful `POST /api/tasks`** request and `201` response.
3. **Successful `GET /api/tasks`** (and/or `GET /api/tasks/{id}`) `200` response.
4. **Successful `PUT /api/tasks/{id}`** request and `200` response.
5. **Successful `DELETE /api/tasks/{id}`** `200` response.
