package router

import (
	"github.com/gin-gonic/gin"
	"github.com/todo-crud-cli/internal/handler"
)

// Setup returns a configured Gin engine.
func Setup(todoHandler *handler.TodoHandler) *gin.Engine {
	r := gin.Default()

	todos := r.Group("/todos")
	{
		todos.POST("", todoHandler.CreateTodo)
		todos.GET("", todoHandler.ListTodos)
		todos.GET("/:id", todoHandler.GetTodo)
		todos.PUT("/:id", todoHandler.UpdateTodo)
		todos.DELETE("/:id", todoHandler.DeleteTodo)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
