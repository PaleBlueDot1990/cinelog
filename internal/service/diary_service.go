package service

import (
	"errors"

	"cinelog/internal/models"
	"cinelog/internal/repository"
)

// DiaryService handles diary business logic.
type DiaryService struct {
	diaryRepo *repository.DiaryRepo
}

// NewDiaryService creates a new DiaryService.
func NewDiaryService(diaryRepo *repository.DiaryRepo) *DiaryService {
	return &DiaryService{diaryRepo: diaryRepo}
}

// Create adds a new diary entry.
func (s *DiaryService) Create(entry *models.DiaryEntry) error {
	if entry.TMDBMovieID == 0 {
		return errors.New("tmdb_movie_id is required")
	}
	if entry.MovieTitle == "" {
		return errors.New("movie_title is required")
	}
	if entry.Rating < 0 || entry.Rating > 5 {
		return errors.New("rating must be between 0 and 5")
	}
	if entry.WatchedOn.IsZero() {
		return errors.New("watched_on date is required")
	}
	return s.diaryRepo.Create(entry)
}

// Update modifies an existing diary entry.
func (s *DiaryService) Update(entry *models.DiaryEntry) error {
	if entry.Rating < 0 || entry.Rating > 5 {
		return errors.New("rating must be between 0 and 5")
	}
	return s.diaryRepo.Update(entry)
}

// Delete removes a diary entry.
func (s *DiaryService) Delete(id, userID uint) error {
	return s.diaryRepo.Delete(id, userID)
}

// GetByID returns a single diary entry.
func (s *DiaryService) GetByID(id, userID uint) (*models.DiaryEntry, error) {
	return s.diaryRepo.FindByID(id, userID)
}

// List returns paginated diary entries.
func (s *DiaryService) List(userID uint, page, perPage int) ([]models.DiaryEntry, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}
	offset := (page - 1) * perPage
	return s.diaryRepo.ListByUser(userID, perPage, offset)
}

// ListByMonth returns diary entries for a specific month.
func (s *DiaryService) ListByMonth(userID uint, year, month int) ([]models.DiaryEntry, error) {
	return s.diaryRepo.ListByMonth(userID, year, month)
}
