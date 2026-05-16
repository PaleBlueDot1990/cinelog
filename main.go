package main

import (
	"fmt"
	"log"
	"net/http"

	"cinelog/internal/config"
	"cinelog/internal/database"
	"cinelog/internal/handler"
	"cinelog/internal/repository"
	"cinelog/internal/router"
	"cinelog/internal/service"
	"cinelog/internal/tmdb"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	db, err := database.Connect(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize TMDB client
	tmdbClient := tmdb.NewClient(cfg.TMDBAPIToken)

	// Initialize repositories
	userRepo := repository.NewUserRepo(db)
	diaryRepo := repository.NewDiaryRepo(db)
	watchlistRepo := repository.NewWatchlistRepo(db)
	listRepo := repository.NewListRepo(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	diaryService := service.NewDiaryService(diaryRepo)
	watchlistService := service.NewWatchlistService(watchlistRepo)
	listService := service.NewListService(listRepo)
	statsService := service.NewStatsService(diaryRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	movieHandler := handler.NewMovieHandler(tmdbClient)
	diaryHandler := handler.NewDiaryHandler(diaryService)
	watchlistHandler := handler.NewWatchlistHandler(watchlistService)
	listHandler := handler.NewListHandler(listService)
	statsHandler := handler.NewStatsHandler(statsService)

	// Setup router
	r := router.New(
		authHandler,
		movieHandler,
		diaryHandler,
		watchlistHandler,
		listHandler,
		statsHandler,
		cfg.JWTSecret,
	)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("🎬 CineLog is running at http://localhost%s", addr)
	log.Printf("📝 Register at http://localhost%s → then start logging movies!", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
