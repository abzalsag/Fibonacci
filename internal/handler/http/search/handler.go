package search

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.SearchService
}

func NewHandler(s *service.SearchService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	minPrice, err := strconv.ParseFloat(q.Get("min_price"), 64)
	if err != nil && q.Get("min_price") != "" {
		http.Error(w, `{"error":"invalid min_price"}`, http.StatusBadRequest)
		return
	}

	maxPrice, err := strconv.ParseFloat(q.Get("max_price"), 64)
	if err != nil && q.Get("max_price") != "" {
		http.Error(w, `{"error":"invalid max_price"}`, http.StatusBadRequest)
		return
	}

	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	filters := postgres.SearchFilters{
		Query:      q.Get("q"),
		CategoryID: q.Get("category_id"),
		StoreID:    q.Get("store_id"),
		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		Sort:       q.Get("sort"),
		Limit:      limit,
		Offset:     offset,
	}

	items, err := h.service.Search(r.Context(), filters)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items":  items,
		"total":  len(items),
		"limit":  filters.Limit,
		"offset": filters.Offset,
	})
}
