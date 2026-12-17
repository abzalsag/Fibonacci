package admin

import (
	"encoding/json"
	"net/http"

	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.AdminService
}

func NewHandler(s *service.AdminService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.Dashboard(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to load dashboard"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"dashboard":   result,
		"data_source": "database",
	})
}
