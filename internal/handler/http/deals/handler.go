package deals

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.DealsService
}

func NewHandler(s *service.DealsService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := h.service.List(r.Context(), limit)
	if err != nil {
		http.Error(w, `{"error":"failed to load deals"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"items": items,
		"total": len(items),
	})
}
