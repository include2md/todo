# Todo REST API Design

## Goal
Build a minimal Todo List RESTful API in Go for demo use, with in-memory storage and Docker Compose deployment.

## Confirmed Decisions
- Framework: Gin
- Storage: in-memory `map[int]Todo` with auto-increment `nextID`
- Response envelope: `{"message": "...", "data": ...}`
- Scope: basic CRUD only

## API
- `GET /todos` list all todos
- `GET /todos/:id` get one todo
- `POST /todos` create todo
- `PUT /todos/:id` update todo
- `DELETE /todos/:id` delete todo

## Data Model
```json
{
  "id": 1,
  "title": "Buy milk",
  "done": false
}
```

## Request Bodies
- `POST /todos`
```json
{
  "title": "Buy milk",
  "done": false
}
```
- `PUT /todos/:id`
```json
{
  "title": "Buy milk",
  "done": true
}
```

## Error Handling
- `400 Bad Request`: invalid JSON, empty title, invalid id
- `404 Not Found`: todo not found
- Success: `200 OK`, `201 Created`
- Error format: `{"message": "...", "data": null}`

## Deployment
- `Dockerfile`: multi-stage build (`golang:1.24-alpine` -> `alpine`)
- `docker-compose.yml`: single service `api`, map `8080:8080`, `restart: unless-stopped`
- Run with `docker compose up --build`

## Verification
- Use curl commands in README for create/list/get/update/delete.
