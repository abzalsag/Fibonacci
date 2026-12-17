package engagement

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.EngagementService
}

func NewHandler(service *service.EngagementService) *Handler {
	return &Handler{service: service}
}

func currentUser(r *http.Request) (string, bool) {
	return middleware.UserIDFromContext(r.Context())
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handler) RedeemCoupon(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Code) == "" {
		http.Error(w, "valid coupon code is required", http.StatusBadRequest)
		return
	}
	result, err := h.service.RedeemCoupon(r.Context(), userID, body.Code)
	if errors.Is(err, postgres.ErrCouponUnavailable) {
		http.Error(w, "coupon unavailable", http.StatusNotFound)
		return
	}
	if errors.Is(err, postgres.ErrCouponAlreadyUsed) {
		http.Error(w, "coupon already used", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "failed to redeem coupon", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusCreated, result)
}

func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	result, err := h.service.Preferences(r.Context(), userID)
	if err != nil {
		http.Error(w, "failed to load preferences", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, result)
}

func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body postgres.UserPreferences
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.UpdatePreferences(r.Context(), userID, body); err != nil {
		http.Error(w, "failed to update preferences", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, body)
}

func (h *Handler) CreateSavedSearch(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body struct {
		Name    string          `json:"name"`
		Query   string          `json:"query"`
		Filters json.RawMessage `json:"filters"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	result, err := h.service.CreateSavedSearch(r.Context(), userID, body.Name, body.Query, body.Filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, result)
}

func (h *Handler) ListSavedSearches(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	items, err := h.service.ListSavedSearches(r.Context(), userID)
	if err != nil {
		http.Error(w, "failed to load saved searches", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) DeleteSavedSearch(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUser(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	deleted, err := h.service.DeleteSavedSearch(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		http.Error(w, "failed to delete saved search", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.Error(w, "saved search not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
