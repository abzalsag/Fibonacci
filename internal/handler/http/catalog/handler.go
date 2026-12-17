package catalog

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.CatalogService
}

func NewHandler(s *service.CatalogService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Categories(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.Categories(r.Context())
	if err != nil {
		writeError(w, 500, "failed to load categories")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (h *Handler) Stores(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.Stores(r.Context())
	if err != nil {
		writeError(w, 500, "failed to load stores")
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

func (h *Handler) Products(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	items, err := h.service.Products(r.Context(), query, limit, offset)
	if err != nil {
		writeError(w, 500, "failed to load products")
		return
	}

	writeJSON(w, 200, map[string]any{
		"items":  items,
		"limit":  limit,
		"offset": offset,
		"query":  query,
	})
}

func (h *Handler) Product(w http.ResponseWriter, r *http.Request) {
	item, err := h.service.Product(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, 500, "failed to load product")
		return
	}
	if item == nil {
		writeError(w, 404, "product not found")
		return
	}
	writeJSON(w, 200, item)
}

func (h *Handler) Offers(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.Offers(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, 500, "failed to load offers")
		return
	}

	result := map[string]any{
		"items":                items,
		"offer_count":          len(items),
		"cheapest_offer":       nil,
		"most_expensive_offer": nil,
		"savings_amount":       0.0,
		"savings_percent":      0.0,
	}

	if len(items) > 0 {
		cheapest := items[0]
		mostExpensive := items[len(items)-1]
		savings := mostExpensive.Price - cheapest.Price
		percent := 0.0

		if mostExpensive.Price > 0 {
			percent = savings / mostExpensive.Price * 100
		}

		result["cheapest_offer"] = cheapest
		result["most_expensive_offer"] = mostExpensive
		result["savings_amount"] = savings
		result["savings_percent"] = percent
	}

	writeJSON(w, 200, result)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
