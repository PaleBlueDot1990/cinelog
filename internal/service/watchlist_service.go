package service

import (
	"errors"

	"cinelog/internal/models"
	"cinelog/internal/repository"
)

// WatchlistService handles watchlist business logic.
type WatchlistService struct {
	watchlistRepo *repository.WatchlistRepo
}

// NewWatchlistService creates a new WatchlistService.
func NewWatchlistService(watchlistRepo *repository.WatchlistRepo) *WatchlistService {
	return &WatchlistService{watchlistRepo: watchlistRepo}
}

// Add adds a movie to the watchlist.
func (s *WatchlistService) Add(item *models.WatchlistItem) error {
	if item.TMDBMovieID == 0 {
		return errors.New("tmdb_movie_id is required")
	}

	exists, err := s.watchlistRepo.Exists(item.UserID, item.TMDBMovieID)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("movie already in watchlist")
	}

	return s.watchlistRepo.Add(item)
}

// Remove removes a movie from the watchlist.
func (s *WatchlistService) Remove(userID uint, tmdbMovieID int) error {
	return s.watchlistRepo.Remove(userID, tmdbMovieID)
}

// List returns all watchlist items for a user.
func (s *WatchlistService) List(userID uint) ([]models.WatchlistItem, error) {
	return s.watchlistRepo.ListByUser(userID)
}

// IsInWatchlist checks if a movie is in the user's watchlist.
func (s *WatchlistService) IsInWatchlist(userID uint, tmdbMovieID int) (bool, error) {
	return s.watchlistRepo.Exists(userID, tmdbMovieID)
}
