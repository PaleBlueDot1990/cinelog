package handler

import (
	"net/http"

	"cinelog/internal/middleware"
	"cinelog/internal/service"
)

// StatsHandler handles statistics HTTP requests.
type StatsHandler struct {
	statsService *service.StatsService
}

// NewStatsHandler creates a new StatsHandler.
func NewStatsHandler(statsService *service.StatsService) *StatsHandler {
	return &StatsHandler{statsService: statsService}
}

// GetStats returns computed viewing statistics.
func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	stats, err := h.statsService.GetStats(userID)
	if err != nil {
		jsonError(w, "failed to compute stats", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, stats, http.StatusOK)
}
