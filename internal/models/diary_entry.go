package models

import "time"

// DiaryEntry represents a single movie viewing log.
type DiaryEntry struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	TMDBMovieID int       `gorm:"not null" json:"tmdb_movie_id"`
	MovieTitle  string    `gorm:"not null;size:500" json:"movie_title"`
	PosterPath  string    `gorm:"size:255" json:"poster_path"`
	Rating      float32   `gorm:"default:0" json:"rating"`     // 0.5 to 5.0 in 0.5 steps
	Review      string    `gorm:"type:text" json:"review"`
	WatchedOn   time.Time `gorm:"not null" json:"watched_on"`
	Rewatched   bool      `gorm:"default:false" json:"rewatched"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
