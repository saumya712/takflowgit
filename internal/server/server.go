package server

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"github.com/saumya712/taskflow/internal/auth"
	"github.com/saumya712/taskflow/internal/task"
)

func New(db *sql.DB) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Task dependencies
	taskRepo := task.NewPostgresRepository(db)
	taskService := task.NewService(taskRepo)
	taskHandler := task.NewHandler(taskService)

	router.POST("/auth/login", auth.Login)

	api := router.Group("/api")
	api.Use(auth.Authmiddleware())

	tasks := api.Group("/tasks")
	{
		tasks.POST("", taskHandler.CreateTask)
		tasks.PATCH("/:id/status", taskHandler.ChangeTaskStatus)
		tasks.GET("", taskHandler.ListTasks)
	}

	return router
}
