package storeanalytics

import (
	"encoding/json"
	"net/http"

	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.StoreAnalyticsService
}

func NewHandler(s *service.StoreAnalyticsService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.List(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to load store analytics"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items": items,
		"total": len(items),
	})
}
