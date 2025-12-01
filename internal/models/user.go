package models

import "time"

// User represents a Telegram user in the basketball app.
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	TelegramID int64  `gorm:"uniqueIndex" json:"telegram_id"`
	Username   string `json:"username"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`

	Points      int       `json:"points"`
	Streak      int       `json:"streak"`
	LastCheckIn time.Time `json:"last_check_in"`
}

// LeaderboardEntry is a projection used for leaderboard responses.
type LeaderboardEntry struct {
	Username string `json:"username"`
	Points   int    `json:"points"`
	Streak   int    `json:"streak"`
}
