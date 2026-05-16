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

// DiaryHandler handles diary entry HTTP requests.
type DiaryHandler struct {
	diaryService *service.DiaryService
}

// NewDiaryHandler creates a new DiaryHandler.
func NewDiaryHandler(diaryService *service.DiaryService) *DiaryHandler {
	return &DiaryHandler{diaryService: diaryService}
}

// List returns paginated diary entries.
func (h *DiaryHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))

	entries, total, err := h.diaryService.List(userID, page, perPage)
	if err != nil {
		jsonError(w, "failed to list diary entries", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{
		"entries": entries,
		"total":   total,
		"page":    page,
	}, http.StatusOK)
}

// Create adds a new diary entry.
func (h *DiaryHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var entry models.DiaryEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	entry.UserID = userID

	if err := h.diaryService.Create(&entry); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	jsonResponse(w, entry, http.StatusCreated)
}

// Update modifies an existing diary entry.
func (h *DiaryHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonError(w, "invalid entry ID", http.StatusBadRequest)
		return
	}

	existing, err := h.diaryService.GetByID(uint(id), userID)
	if err != nil {
		jsonError(w, "entry not found", http.StatusNotFound)
		return
	}

	var input models.DiaryEntry
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	existing.Rating = input.Rating
	existing.Review = input.Review
	existing.WatchedOn = input.WatchedOn
	existing.Rewatched = input.Rewatched

	if err := h.diaryService.Update(existing); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	jsonResponse(w, existing, http.StatusOK)
}

// Delete removes a diary entry.
func (h *DiaryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonError(w, "invalid entry ID", http.StatusBadRequest)
		return
	}

	if err := h.diaryService.Delete(uint(id), userID); err != nil {
		jsonError(w, "failed to delete entry", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"message": "entry deleted"}, http.StatusOK)
}

// Calendar returns diary entries for a specific month.
func (h *DiaryHandler) Calendar(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 1900 {
		jsonError(w, "valid 'year' parameter is required", http.StatusBadRequest)
		return
	}
	month, err := strconv.Atoi(r.URL.Query().Get("month"))
	if err != nil || month < 1 || month > 12 {
		jsonError(w, "valid 'month' parameter (1-12) is required", http.StatusBadRequest)
		return
	}

	entries, err := h.diaryService.ListByMonth(userID, year, month)
	if err != nil {
		jsonError(w, "failed to get calendar entries", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{"entries": entries}, http.StatusOK)
}
