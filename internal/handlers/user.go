package handlers

import (
	"net/http"

	"basket-space/internal/services"
	"github.com/gin-gonic/gin"
)

// UserHandler exposes user-related HTTP handlers.
type UserHandler struct {
	userService *services.UserService
}

// NewUserHandler creates a UserHandler.
func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// RegisterRoutes sets up the user routes.
func (h *UserHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/me", h.Me)
	router.GET("/leaderboard", h.Leaderboard)
}

// Me returns the authenticated user profile.
func (h *UserHandler) Me(c *gin.Context) {
	user, ok := GetUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found in context"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Leaderboard returns the top users ordered by points and streak.
func (h *UserHandler) Leaderboard(c *gin.Context) {
	leaderboard, err := h.userService.Leaderboard(20)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}
