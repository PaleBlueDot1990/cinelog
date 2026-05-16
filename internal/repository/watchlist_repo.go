package repository

import (
	"cinelog/internal/models"
	"time"

	"gorm.io/gorm"
)

// WatchlistRepo handles watchlist database operations.
type WatchlistRepo struct {
	db *gorm.DB
}

// NewWatchlistRepo creates a new WatchlistRepo.
func NewWatchlistRepo(db *gorm.DB) *WatchlistRepo {
	return &WatchlistRepo{db: db}
}

// Add inserts a movie into the watchlist.
func (r *WatchlistRepo) Add(item *models.WatchlistItem) error {
	item.AddedAt = time.Now()
	return r.db.Create(item).Error
}

// Remove removes a movie from the watchlist by TMDB movie ID.
func (r *WatchlistRepo) Remove(userID uint, tmdbMovieID int) error {
	return r.db.Where("user_id = ? AND tmdb_movie_id = ?", userID, tmdbMovieID).
		Delete(&models.WatchlistItem{}).Error
}

// ListByUser returns all watchlist items for a user.
func (r *WatchlistRepo) ListByUser(userID uint) ([]models.WatchlistItem, error) {
	var items []models.WatchlistItem
	err := r.db.Where("user_id = ?", userID).Order("added_at DESC").Find(&items).Error
	return items, err
}

// Exists checks if a movie is already in the user's watchlist.
func (r *WatchlistRepo) Exists(userID uint, tmdbMovieID int) (bool, error) {
	var count int64
	err := r.db.Model(&models.WatchlistItem{}).
		Where("user_id = ? AND tmdb_movie_id = ?", userID, tmdbMovieID).
		Count(&count).Error
	return count > 0, err
}
