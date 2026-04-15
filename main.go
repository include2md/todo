package main

import (
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type TodoStore struct {
	mu     sync.Mutex
	todos  map[int]Todo
	nextID int
}

func newStore() *TodoStore {
	return &TodoStore{
		todos:  make(map[int]Todo),
		nextID: 1,
	}
}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	store := newStore()

	r.GET("/todos", func(c *gin.Context) {
		store.mu.Lock()
		defer store.mu.Unlock()

		list := make([]Todo, 0, len(store.todos))
		for _, todo := range store.todos {
			list = append(list, todo)
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "ok",
			"data":    list,
		})
	})

	r.POST("/todos", func(c *gin.Context) {
		var req struct {
			Title string `json:"title"`
			Done  bool   `json:"done"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid json", "data": nil})
			return
		}
		if strings.TrimSpace(req.Title) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "title is required", "data": nil})
			return
		}

		store.mu.Lock()
		todo := Todo{ID: store.nextID, Title: req.Title, Done: req.Done}
		store.todos[todo.ID] = todo
		store.nextID++
		store.mu.Unlock()

		c.JSON(http.StatusCreated, gin.H{"message": "created", "data": todo})
	})

	r.GET("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "data": nil})
			return
		}

		store.mu.Lock()
		todo, ok := store.todos[id]
		store.mu.Unlock()
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"message": "todo not found", "data": nil})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "ok", "data": todo})
	})

	r.PUT("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "data": nil})
			return
		}

		var req struct {
			Title string `json:"title"`
			Done  bool   `json:"done"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid json", "data": nil})
			return
		}
		if strings.TrimSpace(req.Title) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "title is required", "data": nil})
			return
		}

		store.mu.Lock()
		_, ok := store.todos[id]
		if !ok {
			store.mu.Unlock()
			c.JSON(http.StatusNotFound, gin.H{"message": "todo not found", "data": nil})
			return
		}
		updated := Todo{ID: id, Title: req.Title, Done: req.Done}
		store.todos[id] = updated
		store.mu.Unlock()

		c.JSON(http.StatusOK, gin.H{"message": "updated", "data": updated})
	})

	r.DELETE("/todos/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id", "data": nil})
			return
		}

		store.mu.Lock()
		_, ok := store.todos[id]
		if ok {
			delete(store.todos, id)
		}
		store.mu.Unlock()

		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"message": "todo not found", "data": nil})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "deleted", "data": nil})
	})

	return r
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	if err := setupRouter().Run(":8080"); err != nil {
		panic(err)
	}
}
