package repository

import (
	"cinelog/internal/models"
	"time"

	"gorm.io/gorm"
)

// ListRepo handles custom list database operations.
type ListRepo struct {
	db *gorm.DB
}

// NewListRepo creates a new ListRepo.
func NewListRepo(db *gorm.DB) *ListRepo {
	return &ListRepo{db: db}
}

// Create inserts a new list.
func (r *ListRepo) Create(list *models.List) error {
	return r.db.Create(list).Error
}

// Update updates a list's name and description.
func (r *ListRepo) Update(list *models.List) error {
	return r.db.Model(list).Updates(map[string]interface{}{
		"name":        list.Name,
		"description": list.Description,
	}).Error
}

// Delete removes a list and all its items.
func (r *ListRepo) Delete(id, userID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete all items in the list
		if err := tx.Where("list_id = ?", id).Delete(&models.ListItem{}).Error; err != nil {
			return err
		}
		// Delete the list itself
		return tx.Where("id = ? AND user_id = ?", id, userID).Delete(&models.List{}).Error
	})
}

// FindByID finds a list by ID and user ID, preloading items.
func (r *ListRepo) FindByID(id, userID uint) (*models.List, error) {
	var list models.List
	err := r.db.Preload("Items", func(db *gorm.DB) *gorm.DB {
		return db.Order("position ASC")
	}).Where("id = ? AND user_id = ?", id, userID).First(&list).Error
	if err != nil {
		return nil, err
	}
	return &list, nil
}

// ListByUser returns all lists for a user (without items).
func (r *ListRepo) ListByUser(userID uint) ([]models.List, error) {
	var lists []models.List
	err := r.db.Where("user_id = ?", userID).Order("updated_at DESC").Find(&lists).Error
	return lists, err
}

// AddItem adds a movie to a list.
func (r *ListRepo) AddItem(item *models.ListItem) error {
	item.AddedAt = time.Now()
	// Get the next position
	var maxPos int
	r.db.Model(&models.ListItem{}).Where("list_id = ?", item.ListID).
		Select("COALESCE(MAX(position), 0)").Scan(&maxPos)
	item.Position = maxPos + 1
	return r.db.Create(item).Error
}

// RemoveItem removes a movie from a list.
func (r *ListRepo) RemoveItem(listID uint, tmdbMovieID int) error {
	return r.db.Where("list_id = ? AND tmdb_movie_id = ?", listID, tmdbMovieID).
		Delete(&models.ListItem{}).Error
}
