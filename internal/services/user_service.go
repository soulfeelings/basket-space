package services

import (
	"errors"
	"strings"

	"basket-space/internal/models"
	"gorm.io/gorm"
)

// UserService handles business logic related to users.
type UserService struct {
	db *gorm.DB
}

// NewUserService creates a new UserService.
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// FindOrCreateByTelegram returns an existing user by Telegram ID or creates one if missing.
func (s *UserService) FindOrCreateByTelegram(telegramID int64, username, firstName, lastName string) (*models.User, error) {
	var user models.User
	result := s.db.Where(&models.User{TelegramID: telegramID}).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		user = models.User{
			TelegramID: telegramID,
			Username:   sanitizeUsername(username),
			FirstName:  strings.TrimSpace(firstName),
			LastName:   strings.TrimSpace(lastName),
			Points:     0,
			Streak:     0,
		}
		if err := s.db.Create(&user).Error; err != nil {
			return nil, err
		}
		return &user, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	updated := false
	if username != "" && user.Username != sanitizeUsername(username) {
		user.Username = sanitizeUsername(username)
		updated = true
	}
	if firstName != "" && user.FirstName != strings.TrimSpace(firstName) {
		user.FirstName = strings.TrimSpace(firstName)
		updated = true
	}
	if lastName != "" && user.LastName != strings.TrimSpace(lastName) {
		user.LastName = strings.TrimSpace(lastName)
		updated = true
	}

	if updated {
		if err := s.db.Save(&user).Error; err != nil {
			return nil, err
		}
	}

	return &user, nil
}

// Leaderboard returns the top users ordered by points.
func (s *UserService) Leaderboard(limit int) ([]models.LeaderboardEntry, error) {
	var leaderboard []models.LeaderboardEntry
	if limit <= 0 {
		limit = 20
	}

	if err := s.db.Model(&models.User{}).
		Select("username, points, streak").
		Order("points desc, streak desc").
		Limit(limit).
		Scan(&leaderboard).Error; err != nil {
		return nil, err
	}

	return leaderboard, nil
}

func sanitizeUsername(username string) string {
	return strings.TrimPrefix(strings.TrimSpace(username), "@")
}
