# Todo REST API Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a minimal Go + Gin Todo CRUD REST API with in-memory storage and Docker Compose deployment for demo use.

**Architecture:** A single-process API server exposes CRUD endpoints under `/todos`. Data is stored in a process-local map keyed by integer ID with a mutex for safety and an auto-increment ID counter. Responses use a uniform JSON envelope with `message` and `data`.

**Tech Stack:** Go 1.24, Gin, standard `testing` + `httptest`, Docker, Docker Compose

---

### Task 1: Bootstrap Module and API Skeleton

**Files:**
- Create: `go.mod`
- Create: `main.go`

**Step 1: Write the failing test**
Create `main_test.go` with `TestListTodos_Empty` expecting `GET /todos` returns `200` and `{"message":"ok","data":[]}`.

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL because router/handlers are not implemented.

**Step 3: Write minimal implementation**
- Create `Todo`, `TodoStore`, response helpers, and `setupRouter()`.
- Implement `GET /todos` only.

**Step 4: Run test to verify it passes**
Run: `go test ./...`
Expected: PASS for `TestListTodos_Empty`.

**Step 5: Commit**
Skipped if repository is not initialized.

### Task 2: Add Create and Get-by-ID

**Files:**
- Modify: `main.go`
- Modify: `main_test.go`

**Step 1: Write the failing test**
Add tests:
- `TestCreateTodo_Success` (`POST /todos` -> `201`)
- `TestGetTodoByID_Success` (create then `GET /todos/:id` -> `200`)
- `TestCreateTodo_EmptyTitle` (`400`)

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL because endpoints/validation are missing.

**Step 3: Write minimal implementation**
Implement `POST /todos` and `GET /todos/:id` with id parsing and validation.

**Step 4: Run test to verify it passes**
Run: `go test ./...`
Expected: PASS for new tests.

**Step 5: Commit**
Skipped if repository is not initialized.

### Task 3: Add Update and Delete

**Files:**
- Modify: `main.go`
- Modify: `main_test.go`

**Step 1: Write the failing test**
Add tests:
- `TestUpdateTodo_Success` (`PUT /todos/:id`)
- `TestDeleteTodo_Success` (`DELETE /todos/:id`)
- `TestTodoNotFound` (`404` on get/update/delete)

**Step 2: Run test to verify it fails**
Run: `go test ./...`
Expected: FAIL because update/delete logic is missing.

**Step 3: Write minimal implementation**
Implement `PUT /todos/:id` and `DELETE /todos/:id` with envelope responses.

**Step 4: Run test to verify it passes**
Run: `go test ./...`
Expected: PASS for all tests.

**Step 5: Commit**
Skipped if repository is not initialized.

### Task 4: Add Containerization and Usage Docs

**Files:**
- Create: `Dockerfile`
- Create: `docker-compose.yml`
- Create: `README.md`

**Step 1: Write the failing test**
Operational check: run container build and compose startup.

**Step 2: Run test to verify it fails**
Run: `docker compose up --build`
Expected: If files missing, build fails.

**Step 3: Write minimal implementation**
- Add multi-stage Dockerfile.
- Add compose file exposing `8080`.
- Document run + curl CRUD examples.

**Step 4: Run test to verify it passes**
Run: `docker compose up --build -d && docker compose ps`
Expected: service `api` is running and mapped to `0.0.0.0:8080->8080/tcp`.

**Step 5: Commit**
Skipped if repository is not initialized.
