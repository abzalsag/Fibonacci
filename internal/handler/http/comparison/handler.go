package comparison

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.ComparisonService
}

func NewHandler(s *service.ComparisonService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Compare(w http.ResponseWriter, r *http.Request) {
	ids := strings.Split(r.URL.Query().Get("ids"), ",")

	for i := range ids {
		ids[i] = strings.TrimSpace(ids[i])
		if ids[i] == "" {
			http.Error(w, `{"error":"invalid product IDs"}`, http.StatusBadRequest)
			return
		}
	}

	items, err := h.service.Compare(r.Context(), ids)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items": items,
		"total": len(items),
	})
}
