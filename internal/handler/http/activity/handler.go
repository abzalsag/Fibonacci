package activity

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.ActivityService
}

func NewHandler(s *service.ActivityService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RecordView(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	productID := r.PathValue("product_id")
	if err := h.service.RecordView(r.Context(), userID, productID); err != nil {
		http.Error(w, `{"error":"failed to record view"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "recorded"})
}

func (h *Handler) RecentlyViewed(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.service.RecentlyViewed(r.Context(), userID, limit)
	if err != nil {
		http.Error(w, `{"error":"failed to load recently viewed"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items": items,
		"total": len(items),
	})
}
