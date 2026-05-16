package models

import "time"

// WatchlistItem represents a movie the user wants to watch.
type WatchlistItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	TMDBMovieID int       `gorm:"not null" json:"tmdb_movie_id"`
	MovieTitle  string    `gorm:"not null;size:500" json:"movie_title"`
	PosterPath  string    `gorm:"size:255" json:"poster_path"`
	AddedAt     time.Time `json:"added_at"`
}
