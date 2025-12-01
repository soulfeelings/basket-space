package storage

import (
	"basket-space/internal/models"
	"gorm.io/gorm"
)

// RunMigrations performs schema migrations for the database.
func RunMigrations(db *gorm.DB) error {
	return db.AutoMigrate(&models.User{}, &models.Task{})
}
