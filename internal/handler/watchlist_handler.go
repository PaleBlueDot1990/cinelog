package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cinelog/internal/middleware"
	"cinelog/internal/models"
	"cinelog/internal/service"

	"github.com/go-chi/chi/v5"
)

// WatchlistHandler handles watchlist HTTP requests.
type WatchlistHandler struct {
	watchlistService *service.WatchlistService
}

// NewWatchlistHandler creates a new WatchlistHandler.
func NewWatchlistHandler(watchlistService *service.WatchlistService) *WatchlistHandler {
	return &WatchlistHandler{watchlistService: watchlistService}
}

// List returns all watchlist items.
func (h *WatchlistHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	items, err := h.watchlistService.List(userID)
	if err != nil {
		jsonError(w, "failed to list watchlist", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{"items": items}, http.StatusOK)
}

// Add adds a movie to the watchlist.
func (h *WatchlistHandler) Add(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var item models.WatchlistItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item.UserID = userID

	if err := h.watchlistService.Add(&item); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	jsonResponse(w, item, http.StatusCreated)
}

// Remove removes a movie from the watchlist by TMDB ID.
func (h *WatchlistHandler) Remove(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	tmdbID, err := strconv.Atoi(chi.URLParam(r, "tmdb_id"))
	if err != nil {
		jsonError(w, "invalid tmdb_id", http.StatusBadRequest)
		return
	}

	if err := h.watchlistService.Remove(userID, tmdbID); err != nil {
		jsonError(w, "failed to remove from watchlist", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"message": "removed from watchlist"}, http.StatusOK)
}
