package handlers

import (
	"basket-space/internal/models"
	"github.com/gin-gonic/gin"
)

// UserContextKey is used to store the authenticated user in the Gin context.
const UserContextKey = "currentUser"

// GetUser extracts the current user from the context.
func GetUser(c *gin.Context) (*models.User, bool) {
	value, exists := c.Get(UserContextKey)
	if !exists {
		return nil, false
	}

	user, ok := value.(*models.User)
	return user, ok
}
