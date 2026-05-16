package service

import (
	"errors"

	"cinelog/internal/models"
	"cinelog/internal/repository"
)

// ListService handles custom list business logic.
type ListService struct {
	listRepo *repository.ListRepo
}

// NewListService creates a new ListService.
func NewListService(listRepo *repository.ListRepo) *ListService {
	return &ListService{listRepo: listRepo}
}

// Create creates a new custom list.
func (s *ListService) Create(list *models.List) error {
	if list.Name == "" {
		return errors.New("list name is required")
	}
	return s.listRepo.Create(list)
}

// Update updates a list's metadata.
func (s *ListService) Update(list *models.List) error {
	if list.Name == "" {
		return errors.New("list name is required")
	}
	return s.listRepo.Update(list)
}

// Delete removes a list and all its items.
func (s *ListService) Delete(id, userID uint) error {
	return s.listRepo.Delete(id, userID)
}

// GetByID returns a list with its items.
func (s *ListService) GetByID(id, userID uint) (*models.List, error) {
	return s.listRepo.FindByID(id, userID)
}

// ListAll returns all lists for a user.
func (s *ListService) ListAll(userID uint) ([]models.List, error) {
	return s.listRepo.ListByUser(userID)
}

// AddItem adds a movie to a list.
func (s *ListService) AddItem(item *models.ListItem) error {
	if item.TMDBMovieID == 0 {
		return errors.New("tmdb_movie_id is required")
	}
	return s.listRepo.AddItem(item)
}

// RemoveItem removes a movie from a list.
func (s *ListService) RemoveItem(listID uint, tmdbMovieID int) error {
	return s.listRepo.RemoveItem(listID, tmdbMovieID)
}
