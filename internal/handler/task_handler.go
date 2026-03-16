package handler

import (
	"net/http"
	"strconv"

	"project-management/internal/dto"
	"project-management/internal/middleware"
	"project-management/internal/service"

	"github.com/gin-gonic/gin"
)

// TaskHandler handles HTTP requests for tasks
type TaskHandler struct {
	taskService service.TaskService
}

// NewTaskHandler creates a new TaskHandler
func NewTaskHandler(svc service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: svc}
}

// CreateTask godoc
// POST /api/tasks
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64(middleware.ContextUserID)
	task, err := h.taskService.CreateTask(c.Request.Context(), req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetTask godoc
// GET /api/tasks/:id
func (h *TaskHandler) GetTask(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	task, err := h.taskService.GetTask(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// ListTasks godoc
// GET /api/tasks  (admin: all tasks, user: their assigned tasks)
func (h *TaskHandler) ListTasks(c *gin.Context) {
	role := c.GetString(middleware.ContextRole)
	userID := c.GetInt64(middleware.ContextUserID)

	var tasks []dto.TaskResponse
	var err error

	if role == "admin" {
		tasks, err = h.taskService.ListTasks(c.Request.Context())
	} else {
		tasks, err = h.taskService.ListMyTasks(c.Request.Context(), userID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tasks": tasks})
}

// UpdateTask godoc
// PUT /api/tasks/:id
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)

	task, err := h.taskService.UpdateTask(c.Request.Context(), id, req, userID, role)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "task not found" {
			status = http.StatusNotFound
		} else if err.Error()[:9] == "forbidden" {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateTaskStatus godoc
// PATCH /api/tasks/:id/status
func (h *TaskHandler) UpdateTaskStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	var req dto.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt64(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)

	task, err := h.taskService.UpdateTaskStatus(c.Request.Context(), id, req, userID, role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask godoc
// DELETE /api/tasks/:id
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	userID := c.GetInt64(middleware.ContextUserID)
	role := c.GetString(middleware.ContextRole)

	if err := h.taskService.DeleteTask(c.Request.Context(), id, userID, role); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "task not found" {
			status = http.StatusNotFound
		} else if len(err.Error()) >= 9 && err.Error()[:9] == "forbidden" {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "task deleted successfully"})
}

// Dashboard godoc
// GET /api/dashboard
func (h *TaskHandler) Dashboard(c *gin.Context) {
	userID := c.GetInt64(middleware.ContextUserID)
	email := c.GetString(middleware.ContextEmail)
	role := c.GetString(middleware.ContextRole)

	userInfo := dto.UserInfo{
		ID:    userID,
		Email: email,
		Role:  role,
	}

	dashboard, err := h.taskService.GetDashboard(c.Request.Context(), userID, userInfo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dashboard)
}
