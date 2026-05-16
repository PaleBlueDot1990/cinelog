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

// ListHandler handles custom list HTTP requests.
type ListHandler struct {
	listService *service.ListService
}

// NewListHandler creates a new ListHandler.
func NewListHandler(listService *service.ListService) *ListHandler {
	return &ListHandler{listService: listService}
}

// ListAll returns all custom lists.
func (h *ListHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	lists, err := h.listService.ListAll(userID)
	if err != nil {
		jsonError(w, "failed to list custom lists", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]interface{}{"lists": lists}, http.StatusOK)
}

// GetByID returns a single list with its items.
func (h *ListHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonError(w, "invalid list ID", http.StatusBadRequest)
		return
	}

	list, err := h.listService.GetByID(uint(id), userID)
	if err != nil {
		jsonError(w, "list not found", http.StatusNotFound)
		return
	}

	jsonResponse(w, list, http.StatusOK)
}

// Create creates a new custom list.
func (h *ListHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var list models.List
	if err := json.NewDecoder(r.Body).Decode(&list); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	list.UserID = userID

	if err := h.listService.Create(&list); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	jsonResponse(w, list, http.StatusCreated)
}

// Update updates a list's name and description.
func (h *ListHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonError(w, "invalid list ID", http.StatusBadRequest)
		return
	}

	existing, err := h.listService.GetByID(uint(id), userID)
	if err != nil {
		jsonError(w, "list not found", http.StatusNotFound)
		return
	}

	var input models.List
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	existing.Name = input.Name
	existing.Description = input.Description

	if err := h.listService.Update(existing); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	jsonResponse(w, existing, http.StatusOK)
}

// Delete removes a custom list.
func (h *ListHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonError(w, "invalid list ID", http.StatusBadRequest)
		return
	}

	if err := h.listService.Delete(uint(id), userID); err != nil {
		jsonError(w, "failed to delete list", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"message": "list deleted"}, http.StatusOK)
}

// AddItem adds a movie to a list.
func (h *ListHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonError(w, "invalid list ID", http.StatusBadRequest)
		return
	}

	var item models.ListItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item.ListID = uint(id)

	if err := h.listService.AddItem(&item); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	jsonResponse(w, item, http.StatusCreated)
}

// RemoveItem removes a movie from a list.
func (h *ListHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonError(w, "invalid list ID", http.StatusBadRequest)
		return
	}
	tmdbID, err := strconv.Atoi(chi.URLParam(r, "tmdb_id"))
	if err != nil {
		jsonError(w, "invalid tmdb_id", http.StatusBadRequest)
		return
	}

	if err := h.listService.RemoveItem(uint(id), tmdbID); err != nil {
		jsonError(w, "failed to remove item", http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"message": "item removed"}, http.StatusOK)
}
