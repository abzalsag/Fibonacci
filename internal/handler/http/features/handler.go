package features

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.FeaturesService
}

func NewHandler(s *service.FeaturesService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Favorites(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized")
		return
	}

	items, err := h.service.Favorites(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "failed to load favorites")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (h *Handler) AddFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized")
		return
	}

	var body struct {
		ProductID string `json:"product_id"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.ProductID == "" {
		writeError(w, 400, "product_id is required")
		return
	}

	if err := h.service.AddFavorite(r.Context(), userID, body.ProductID); err != nil {
		writeError(w, 500, "failed to add favorite")
		return
	}
	writeJSON(w, 201, map[string]string{"status": "added"})
}

func (h *Handler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized")
		return
	}

	if err := h.service.RemoveFavorite(r.Context(), userID, r.PathValue("id")); err != nil {
		writeError(w, 500, "failed to remove favorite")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "removed"})
}

func (h *Handler) Alerts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized")
		return
	}

	items, err := h.service.Alerts(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "failed to load alerts")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (h *Handler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized")
		return
	}

	var body struct {
		ProductID   string  `json:"product_id"`
		TargetPrice float64 `json:"target_price"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.ProductID == "" {
		writeError(w, 400, "product_id and target_price are required")
		return
	}

	item, err := h.service.CreateAlert(r.Context(), userID, body.ProductID, body.TargetPrice)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}
	writeJSON(w, 201, item)
}

func (h *Handler) DeleteAlert(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized")
		return
	}

	if err := h.service.DeleteAlert(r.Context(), userID, r.PathValue("id")); err != nil {
		writeError(w, 500, "failed to delete alert")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "deleted"})
}

func (h *Handler) PriceHistory(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.History(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, 500, "failed to load price history")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func parsePrice(value string) float64 {
	price, _ := strconv.ParseFloat(value, 64)
	return price
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (h *Handler) Notifications(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, 401, "unauthorized")
		return
	}

	items, err := h.service.Notifications(r.Context(), userID)
	if err != nil {
		writeError(w, 500, "failed to load notifications")
		return
	}

	writeJSON(w, 200, map[string]any{"items": items})
}
