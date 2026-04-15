package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type apiResp struct {
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func TestListTodos_Empty(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/todos", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp apiResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Message != "ok" {
		t.Fatalf("expected message ok, got %q", resp.Message)
	}

	var todos []Todo
	if err := json.Unmarshal(resp.Data, &todos); err != nil {
		t.Fatalf("failed to unmarshal data: %v", err)
	}

	if len(todos) != 0 {
		t.Fatalf("expected empty todo list, got %d", len(todos))
	}
}

func TestCreateTodo_Success(t *testing.T) {
	router := setupRouter()

	body := bytes.NewBufferString(`{"title":"Buy milk","done":false}`)
	req := httptest.NewRequest(http.MethodPost, "/todos", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var resp apiResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp.Message != "created" {
		t.Fatalf("expected message created, got %q", resp.Message)
	}

	var todo Todo
	if err := json.Unmarshal(resp.Data, &todo); err != nil {
		t.Fatalf("failed to unmarshal data: %v", err)
	}
	if todo.ID != 1 || todo.Title != "Buy milk" || todo.Done {
		t.Fatalf("unexpected todo: %+v", todo)
	}
}

func TestGetTodoByID_Success(t *testing.T) {
	router := setupRouter()
	createReq := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":"Task","done":false}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	req := httptest.NewRequest(http.MethodGet, "/todos/1", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestCreateTodo_EmptyTitle(t *testing.T) {
	router := setupRouter()

	body := bytes.NewBufferString(`{"title":"   ","done":false}`)
	req := httptest.NewRequest(http.MethodPost, "/todos", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUpdateTodo_Success(t *testing.T) {
	router := setupRouter()

	createReq := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":"Old","done":false}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	updateReq := httptest.NewRequest(http.MethodPut, "/todos/1", bytes.NewBufferString(`{"title":"New","done":true}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateRec := httptest.NewRecorder()
	router.ServeHTTP(updateRec, updateReq)

	if updateRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", updateRec.Code)
	}
}

func TestDeleteTodo_Success(t *testing.T) {
	router := setupRouter()

	createReq := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":"To delete","done":false}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	deleteReq := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
	deleteRec := httptest.NewRecorder()
	router.ServeHTTP(deleteRec, deleteReq)

	if deleteRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", deleteRec.Code)
	}
}

func TestTodoNotFound(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/todos/123", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on get, got %d", rec.Code)
	}

	updateReq := httptest.NewRequest(http.MethodPut, "/todos/123", bytes.NewBufferString(`{"title":"x","done":false}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateRec := httptest.NewRecorder()
	router.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on update, got %d", updateRec.Code)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/todos/123", nil)
	deleteRec := httptest.NewRecorder()
	router.ServeHTTP(deleteRec, deleteReq)
	if deleteRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on delete, got %d", deleteRec.Code)
	}
}
