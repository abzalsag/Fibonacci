package discovery

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.DiscoveryService
}

func NewHandler(service *service.DiscoveryService) *Handler {
	return &Handler{service: service}
}

func parseLimit(r *http.Request, fallback int) int {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		return fallback
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func respond(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handler) Trending(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.Trending(r.Context(), parseLimit(r, 10))
	if err != nil {
		http.Error(w, "failed to load trending products", http.StatusInternalServerError)
		return
	}
	respond(w, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) PopularCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.PopularCategories(r.Context(), parseLimit(r, 10))
	if err != nil {
		http.Error(w, "failed to load popular categories", http.StatusInternalServerError)
		return
	}
	respond(w, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) Suggestions(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		respond(w, map[string]any{"items": []any{}, "total": 0})
		return
	}
	if len(query) > 100 {
		http.Error(w, "query is too long", http.StatusBadRequest)
		return
	}

	items, err := h.service.Suggestions(r.Context(), query, parseLimit(r, 10))
	if err != nil {
		http.Error(w, "failed to load suggestions", http.StatusInternalServerError)
		return
	}
	respond(w, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) PriceDrops(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.PriceDrops(r.Context(), parseLimit(r, 10))
	if err != nil {
		http.Error(w, "failed to load price drops", http.StatusInternalServerError)
		return
	}
	respond(w, map[string]any{"items": items, "total": len(items)})
}
