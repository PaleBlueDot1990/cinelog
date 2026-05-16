package router

import (
	"net/http"

	"cinelog/internal/handler"
	"cinelog/internal/middleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// New creates and configures the Chi router with all routes.
func New(
	authHandler *handler.AuthHandler,
	movieHandler *handler.MovieHandler,
	diaryHandler *handler.DiaryHandler,
	watchlistHandler *handler.WatchlistHandler,
	listHandler *handler.ListHandler,
	statsHandler *handler.StatsHandler,
	jwtSecret string,
) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Compress(5))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Public routes
	r.Post("/api/register", authHandler.Register)
	r.Post("/api/login", authHandler.Login)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(jwtSecret))

		// Movies (TMDB proxy)
		r.Get("/api/movies/search", movieHandler.Search)
		r.Get("/api/movies/trending", movieHandler.Trending)
		r.Get("/api/movies/genres", movieHandler.Genres)
		r.Get("/api/movies/{id}", movieHandler.GetDetails)

		// Diary
		r.Get("/api/diary", diaryHandler.List)
		r.Post("/api/diary", diaryHandler.Create)
		r.Put("/api/diary/{id}", diaryHandler.Update)
		r.Delete("/api/diary/{id}", diaryHandler.Delete)
		r.Get("/api/diary/calendar", diaryHandler.Calendar)

		// Watchlist
		r.Get("/api/watchlist", watchlistHandler.List)
		r.Post("/api/watchlist", watchlistHandler.Add)
		r.Delete("/api/watchlist/{tmdb_id}", watchlistHandler.Remove)

		// Custom Lists
		r.Get("/api/lists", listHandler.ListAll)
		r.Post("/api/lists", listHandler.Create)
		r.Get("/api/lists/{id}", listHandler.GetByID)
		r.Put("/api/lists/{id}", listHandler.Update)
		r.Delete("/api/lists/{id}", listHandler.Delete)
		r.Post("/api/lists/{id}/items", listHandler.AddItem)
		r.Delete("/api/lists/{id}/items/{tmdb_id}", listHandler.RemoveItem)

		// Stats
		r.Get("/api/stats", statsHandler.GetStats)
	})

	// Serve frontend static files
	fileServer := http.FileServer(http.Dir("web"))
	r.Handle("/*", fileServer)

	return r
}
