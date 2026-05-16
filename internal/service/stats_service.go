package service

import (
	"fmt"

	"cinelog/internal/repository"
)

// StatsService computes viewing statistics.
type StatsService struct {
	diaryRepo *repository.DiaryRepo
}

// NewStatsService creates a new StatsService.
func NewStatsService(diaryRepo *repository.DiaryRepo) *StatsService {
	return &StatsService{diaryRepo: diaryRepo}
}

// Stats holds all computed statistics.
type Stats struct {
	TotalMovies        int                `json:"total_movies"`
	TotalHoursWatched  float64            `json:"total_hours_watched"`
	AverageRating      float64            `json:"average_rating"`
	RatingDistribution map[string]int     `json:"rating_distribution"`
	MonthlyActivity    map[string]int     `json:"monthly_activity"`
	TopMoviesByRating  []MovieStat        `json:"top_movies_by_rating"`
}

// MovieStat holds basic movie info for stats display.
type MovieStat struct {
	TMDBMovieID int     `json:"tmdb_movie_id"`
	MovieTitle  string  `json:"movie_title"`
	PosterPath  string  `json:"poster_path"`
	Rating      float32 `json:"rating"`
}

// GetStats computes all viewing statistics for a user.
func (s *StatsService) GetStats(userID uint) (*Stats, error) {
	entries, err := s.diaryRepo.GetAllByUser(userID)
	if err != nil {
		return nil, err
	}

	stats := &Stats{
		TotalMovies:        len(entries),
		RatingDistribution: make(map[string]int),
		MonthlyActivity:    make(map[string]int),
		TopMoviesByRating:  []MovieStat{},
	}

	if len(entries) == 0 {
		return stats, nil
	}

	var totalRating float64
	var ratedCount int

	for _, entry := range entries {
		// Rating distribution (0.5, 1.0, 1.5, ... 5.0)
		if entry.Rating > 0 {
			key := ratingKey(entry.Rating)
			stats.RatingDistribution[key]++
			totalRating += float64(entry.Rating)
			ratedCount++
		}

		// Monthly activity
		monthKey := entry.WatchedOn.Format("2006-01")
		stats.MonthlyActivity[monthKey]++
	}

	// Average rating
	if ratedCount > 0 {
		stats.AverageRating = totalRating / float64(ratedCount)
	}

	// Top movies by rating (top 10)
	type ratedMovie struct {
		entry  int
		rating float32
	}
	var topMovies []MovieStat
	for _, entry := range entries {
		if entry.Rating >= 4.0 {
			topMovies = append(topMovies, MovieStat{
				TMDBMovieID: entry.TMDBMovieID,
				MovieTitle:  entry.MovieTitle,
				PosterPath:  entry.PosterPath,
				Rating:      entry.Rating,
			})
		}
	}
	// Sort by rating descending, limit to 10
	for i := 0; i < len(topMovies); i++ {
		for j := i + 1; j < len(topMovies); j++ {
			if topMovies[j].Rating > topMovies[i].Rating {
				topMovies[i], topMovies[j] = topMovies[j], topMovies[i]
			}
		}
	}
	if len(topMovies) > 10 {
		topMovies = topMovies[:10]
	}
	stats.TopMoviesByRating = topMovies

	return stats, nil
}

// ratingKey formats a float32 rating as a string key (e.g., "4.5").
func ratingKey(rating float32) string {
	if rating == float32(int(rating)) {
		return fmt.Sprintf("%.1f", rating)
	}
	return fmt.Sprintf("%.1f", rating)
}
