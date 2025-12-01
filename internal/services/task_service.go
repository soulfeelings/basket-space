package services

import (
	"errors"
	"time"

	"basket-space/internal/models"
	"gorm.io/gorm"
)

var (
	// ErrAlreadyCheckedIn is returned when the user already checked in today.
	ErrAlreadyCheckedIn = errors.New("already checked in today")
)

// TaskService contains business logic around tasks and gamification.
type TaskService struct {
	db *gorm.DB
}

// NewTaskService constructs a TaskService.
func NewTaskService(db *gorm.DB) *TaskService {
	return &TaskService{db: db}
}

// EnsureDefaultTasks seeds baseline tasks for a user if they have none.
func (s *TaskService) EnsureDefaultTasks(userID uint) error {
	var count int64
	if err := s.db.Model(&models.Task{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	tasks := []models.Task{
		{Title: "Shootaround", Description: "Take 50 practice shots", Points: 15, UserID: userID},
		{Title: "Ball Handling", Description: "10 minutes of dribbling drills", Points: 10, UserID: userID},
		{Title: "Stretching", Description: "5-minute warm-up before playing", Points: 5, UserID: userID},
	}
	return s.db.Create(&tasks).Error
}

// ListForUser returns all tasks for a user ordered by creation date.
func (s *TaskService) ListForUser(userID uint) ([]models.Task, error) {
	var tasks []models.Task
	if err := s.db.Where("user_id = ?", userID).Order("created_at desc").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// Complete marks a task as complete and rewards points.
func (s *TaskService) Complete(taskID uint, user *models.User) (*models.Task, error) {
	var task models.Task
	if err := s.db.Where("id = ? AND user_id = ?", taskID, user.ID).First(&task).Error; err != nil {
		return nil, err
	}

	if task.Completed {
		return &task, nil
	}

	now := time.Now().UTC()
	task.Completed = true
	task.CompletedAt = &now

	user.Points += task.Points

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&task).Error; err != nil {
			return err
		}
		if err := tx.Save(user).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &task, nil
}

// CheckIn records a daily check-in, updating streak and points.
func (s *TaskService) CheckIn(user *models.User) (int, error) {
	now := time.Now().UTC()

	if isSameDay(user.LastCheckIn, now) {
		return 0, ErrAlreadyCheckedIn
	}

	if isPreviousDay(user.LastCheckIn, now) {
		user.Streak++
	} else {
		user.Streak = 1
	}

	pointsAwarded := 10 + user.Streak // base + streak bonus
	user.Points += pointsAwarded
	user.LastCheckIn = now

	checkInTask := models.Task{
		Title:       "Daily Check-In",
		Description: "You checked in and kept your streak alive!",
		Points:      pointsAwarded,
		Completed:   true,
		CompletedAt: &now,
		UserID:      user.ID,
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(user).Error; err != nil {
			return err
		}
		if err := tx.Create(&checkInTask).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return 0, err
	}

	return pointsAwarded, nil
}

func isSameDay(t1, t2 time.Time) bool {
	if t1.IsZero() || t2.IsZero() {
		return false
	}
	return t1.In(time.UTC).Format("2006-01-02") == t2.In(time.UTC).Format("2006-01-02")
}

func isPreviousDay(t1, t2 time.Time) bool {
	if t1.IsZero() || t2.IsZero() {
		return false
	}
	prev := t2.AddDate(0, 0, -1)
	return t1.In(time.UTC).Format("2006-01-02") == prev.In(time.UTC).Format("2006-01-02")
}
