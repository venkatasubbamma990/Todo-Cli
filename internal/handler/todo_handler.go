package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/todo-crud-cli/internal/model"
	"github.com/todo-crud-cli/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TodoHandler handles HTTP requests for todos.
type TodoHandler struct {
	repo *repository.TodoRepository
}

// NewTodoHandler returns a new TodoHandler.
func NewTodoHandler(repo *repository.TodoRepository) *TodoHandler {
	return &TodoHandler{repo: repo}
}

// CreateTodo godoc
// @Summary Create a todo
// @Router /todos [post]
func (h *TodoHandler) CreateTodo(c *gin.Context) {
	var input model.CreateTodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo := &model.Todo{
		Title:       input.Title,
		Description: input.Description,
		Completed:   false,
	}
	if err := h.repo.Create(c.Request.Context(), todo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, todo)
}

// GetTodo godoc
// @Summary Get a todo by ID
// @Router /todos/:id [get]
func (h *TodoHandler) GetTodo(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	todo, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if todo == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

// ListTodos godoc
// @Summary List todos
// @Router /todos [get]
func (h *TodoHandler) ListTodos(c *gin.Context) {
	var completed *bool
	if v := c.Query("completed"); v != "" {
		b := v == "true" || v == "1"
		completed = &b
	}

	todos, err := h.repo.FindAll(c.Request.Context(), completed)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if todos == nil {
		todos = []*model.Todo{}
	}
	c.JSON(http.StatusOK, todos)
}

// UpdateTodo godoc
// @Summary Update a todo
// @Router /todos/:id [put]
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var input model.UpdateTodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo, err := h.repo.Update(c.Request.Context(), id, &input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if todo == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

// DeleteTodo godoc
// @Summary Delete a todo
// @Router /todos/:id [delete]
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	deleted, err := h.repo.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
