package handlers

import (
	"net/http"
	"strconv"

	"basket-space/internal/services"
	"github.com/gin-gonic/gin"
)

// TaskHandler exposes task-related HTTP handlers.
type TaskHandler struct {
	taskService *services.TaskService
}

// NewTaskHandler creates a TaskHandler.
func NewTaskHandler(taskService *services.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// RegisterRoutes sets up the task routes.
func (h *TaskHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/tasks", h.List)
	router.POST("/tasks/:id/complete", h.Complete)
	router.POST("/tasks/checkin", h.CheckIn)
}

// List returns the authenticated user's tasks.
func (h *TaskHandler) List(c *gin.Context) {
	user, ok := GetUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found in context"})
		return
	}

	if err := h.taskService.EnsureDefaultTasks(user.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tasks, err := h.taskService.ListForUser(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// Complete marks a task completed and rewards the user.
func (h *TaskHandler) Complete(c *gin.Context) {
	user, ok := GetUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found in context"})
		return
	}

	idParam := c.Param("id")
	taskID, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	task, err := h.taskService.Complete(uint(taskID), user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// CheckIn handles daily check-in via HTTP.
func (h *TaskHandler) CheckIn(c *gin.Context) {
	user, ok := GetUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found in context"})
		return
	}

	points, err := h.taskService.CheckIn(user)
	if err != nil {
		status := http.StatusInternalServerError
		if err == services.ErrAlreadyCheckedIn {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "Check-in successful",
		"points_awarded":   points,
		"current_points":   user.Points,
		"current_streak":   user.Streak,
		"last_check_in_at": user.LastCheckIn,
	})
}
