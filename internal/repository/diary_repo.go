package repository

import (
	"cinelog/internal/models"
	"time"

	"gorm.io/gorm"
)

// DiaryRepo handles diary entry database operations.
type DiaryRepo struct {
	db *gorm.DB
}

// NewDiaryRepo creates a new DiaryRepo.
func NewDiaryRepo(db *gorm.DB) *DiaryRepo {
	return &DiaryRepo{db: db}
}

// Create inserts a new diary entry.
func (r *DiaryRepo) Create(entry *models.DiaryEntry) error {
	return r.db.Create(entry).Error
}

// Update updates an existing diary entry.
func (r *DiaryRepo) Update(entry *models.DiaryEntry) error {
	return r.db.Save(entry).Error
}

// Delete removes a diary entry by ID and user ID.
func (r *DiaryRepo) Delete(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.DiaryEntry{}).Error
}

// FindByID finds a diary entry by ID and user ID.
func (r *DiaryRepo) FindByID(id, userID uint) (*models.DiaryEntry, error) {
	var entry models.DiaryEntry
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&entry).Error
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

// ListByUser returns all diary entries for a user, ordered by watched_on descending.
func (r *DiaryRepo) ListByUser(userID uint, limit, offset int) ([]models.DiaryEntry, int64, error) {
	var entries []models.DiaryEntry
	var total int64

	r.db.Model(&models.DiaryEntry{}).Where("user_id = ?", userID).Count(&total)

	err := r.db.Where("user_id = ?", userID).
		Order("watched_on DESC").
		Limit(limit).
		Offset(offset).
		Find(&entries).Error

	return entries, total, err
}

// ListByMonth returns diary entries for a specific year/month for a user.
func (r *DiaryRepo) ListByMonth(userID uint, year, month int) ([]models.DiaryEntry, error) {
	var entries []models.DiaryEntry
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, 0)

	err := r.db.Where("user_id = ? AND watched_on >= ? AND watched_on < ?", userID, startDate, endDate).
		Order("watched_on DESC").
		Find(&entries).Error

	return entries, err
}

// CountByUser returns the total number of diary entries for a user.
func (r *DiaryRepo) CountByUser(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.DiaryEntry{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

// GetAllByUser returns all diary entries for a user (used for stats).
func (r *DiaryRepo) GetAllByUser(userID uint) ([]models.DiaryEntry, error) {
	var entries []models.DiaryEntry
	err := r.db.Where("user_id = ?", userID).Find(&entries).Error
	return entries, err
}
