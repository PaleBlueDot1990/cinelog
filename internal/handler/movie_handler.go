package handler

import (
	"net/http"
	"strconv"

	"cinelog/internal/tmdb"

	"github.com/go-chi/chi/v5"
)

// MovieHandler handles movie-related HTTP requests (TMDB proxy).
type MovieHandler struct {
	tmdbClient *tmdb.Client
}

// NewMovieHandler creates a new MovieHandler.
func NewMovieHandler(tmdbClient *tmdb.Client) *MovieHandler {
	return &MovieHandler{tmdbClient: tmdbClient}
}

// Search handles movie search requests.
func (h *MovieHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		jsonError(w, "query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	result, err := h.tmdbClient.SearchMovies(r.Context(), query, page)
	if err != nil {
		jsonError(w, "failed to search movies: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, result, http.StatusOK)
}

// GetDetails handles getting movie details by TMDB ID.
func (h *MovieHandler) GetDetails(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonError(w, "invalid movie ID", http.StatusBadRequest)
		return
	}

	movie, err := h.tmdbClient.GetMovie(r.Context(), id)
	if err != nil {
		jsonError(w, "failed to get movie details: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, movie, http.StatusOK)
}

// Trending handles getting trending movies.
func (h *MovieHandler) Trending(w http.ResponseWriter, r *http.Request) {
	timeWindow := r.URL.Query().Get("window")
	if timeWindow != "day" && timeWindow != "week" {
		timeWindow = "week"
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	result, err := h.tmdbClient.GetTrending(r.Context(), timeWindow, page)
	if err != nil {
		jsonError(w, "failed to get trending movies: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, result, http.StatusOK)
}

// Genres handles getting the list of movie genres.
func (h *MovieHandler) Genres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.tmdbClient.GetGenres(r.Context())
	if err != nil {
		jsonError(w, "failed to get genres: "+err.Error(), http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{"genres": genres}, http.StatusOK)
}
