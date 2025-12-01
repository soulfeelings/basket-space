package models

import "time"

// Task represents a gamified task assigned to a user.
type Task struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Title       string `json:"title"`
	Description string `json:"description"`
	Points      int    `json:"points"`
	Completed   bool   `json:"completed"`

	CompletedAt *time.Time `json:"completed_at"`
	UserID      uint       `gorm:"index" json:"user_id"`
}
