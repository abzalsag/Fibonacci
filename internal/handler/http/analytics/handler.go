package analytics

import (
	"encoding/json"
	"net/http"

	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.AnalyticsService
}

func NewHandler(s *service.AnalyticsService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) ProductPrices(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("id")
	if productID == "" {
		http.Error(w, `{"error":"product id required"}`, http.StatusBadRequest)
		return
	}

	items, err := h.service.ProductPrices(r.Context(), productID)
	if err != nil {
		http.Error(w, `{"error":"failed to load price analytics"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items": items,
		"total": len(items),
	})
}
