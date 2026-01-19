package task

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/saumya712/taskflow/internal/domain"
)

// Handler handles HTTP requests related to tasks
type Handler struct {
	service *Service
}

// NewHandler creates a new Task handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// CreateTask handles POST /tasks
func (h *Handler) CreateTask(c *gin.Context) {

	// ---- 1. Parse request body ----
	var req struct {
		Title       string     `json:"title"`
		Description string     `json:"description"`
		DueDate     *time.Time `json:"due_date"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// ---- 2. Get authenticated user from context ----
	userID := c.GetString("userid")
	role := c.GetString("role")

	user := domain.User{
		ID:   userID,
		Role: domain.Role(role),
	}

	// ---- 3. (TEMP) Mock project ----
	// Later this will come from DB
	project := domain.Project{
		ID:     "project-123",
		Status: domain.ProjectActive,
	}

	// ---- 4. Call service layer ----
	task, err := h.service.CreateTask(
		project,
		user,
		req.Title,
		req.Description,
		req.DueDate,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// ---- 5. Return response ----
	c.JSON(http.StatusCreated, task)
}

// ChangeTaskStatus handles PATCH /tasks/:id/status
func (h *Handler) ChangeTaskStatus(c *gin.Context) {

	taskID := c.Param("id")

	var req struct {
		Status domain.TaskStatus `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	// ---- Get authenticated user ----
	user := domain.User{
		ID: c.GetString("userid"),
	}

	// ---- (TEMP) Mock task ----
	// Later this comes from DB
	err := h.service.ChangeTaskStatus(
		taskID,
		user,
		req.Status,
	)

	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "task status updated successfully",
	})

}
func (h *Handler) ListTasks(c *gin.Context) {

	userID := c.GetString("userid")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	tasks, err := h.service.ListTasksForUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch tasks",
		})
		return
	}

	c.JSON(http.StatusOK, tasks)
}
