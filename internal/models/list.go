package models

import "time"

// List represents a custom user-created movie list.
type List struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"index;not null" json:"user_id"`
	Name        string     `gorm:"not null;size:255" json:"name"`
	Description string     `gorm:"type:text" json:"description"`
	Items       []ListItem `gorm:"foreignKey:ListID" json:"items,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ListItem represents a movie within a custom list.
type ListItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ListID      uint      `gorm:"index;not null" json:"list_id"`
	TMDBMovieID int       `gorm:"not null" json:"tmdb_movie_id"`
	MovieTitle  string    `gorm:"not null;size:500" json:"movie_title"`
	PosterPath  string    `gorm:"size:255" json:"poster_path"`
	Position    int       `gorm:"default:0" json:"position"`
	AddedAt     time.Time `json:"added_at"`
}
