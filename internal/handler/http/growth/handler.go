package growth

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.GrowthService
}

func NewHandler(s *service.GrowthService) *Handler {
	return &Handler{service: s}
}

func getUserID(r *http.Request) (string, bool) {
	return middleware.UserIDFromContext(r.Context())
}

func respond(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (h *Handler) Coupons(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.service.Coupons(r.Context(), limit)
	if err != nil {
		http.Error(w, "failed to load coupons", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"total": len(items),
	})
}

func (h *Handler) AddWatch(w http.ResponseWriter, r *http.Request) {
	uid, ok := getUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		ProductID   string  `json:"product_id"`
		TargetPrice float64 `json:"target_price"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.AddWatch(r.Context(), uid, req.ProductID, req.TargetPrice); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, map[string]string{"status": "watching"})
}

func (h *Handler) Watchlist(w http.ResponseWriter, r *http.Request) {
	uid, ok := getUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	items, err := h.service.Watchlist(r.Context(), uid)
	if err != nil {
		http.Error(w, "failed to load watchlist", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"items": items, "total": len(items)})
}

func (h *Handler) RemoveWatch(w http.ResponseWriter, r *http.Request) {
	uid, ok := getUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.service.RemoveWatch(r.Context(), uid, r.PathValue("id")); err != nil {
		http.Error(w, "failed to remove watch", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RecordActivity(w http.ResponseWriter, r *http.Request) {
	uid, ok := getUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		EventType  string `json:"event_type"`
		EntityType string `json:"entity_type"`
		EntityID   string `json:"entity_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.service.RecordActivity(r.Context(), uid, req.EventType, req.EntityType, req.EntityID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, map[string]string{"status": "recorded"})
}

func (h *Handler) ActivitySummary(w http.ResponseWriter, r *http.Request) {
	uid, ok := getUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	result, err := h.service.ActivitySummary(r.Context(), uid)
	if err != nil {
		http.Error(w, "failed to load activity summary", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, result)
}

func (h *Handler) Activity(w http.ResponseWriter, r *http.Request) {
	uid, ok := getUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.service.Activity(r.Context(), uid, limit)
	if err != nil {
		http.Error(w, "failed to load activity", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"items": items, "total": len(items)})
}

func (h *Handler) ExportProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.service.ExportProducts(r.Context())
	if err != nil {
		http.Error(w, "failed to export products", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="fibonacci-products.csv"`)

	writer := csv.NewWriter(w)
	_ = writer.Write([]string{
		"product_id", "title", "brand", "category",
		"lowest_price", "offer_count",
	})
	for _, item := range rows {
		_ = writer.Write([]string{
			item.ProductID,
			item.Title,
			item.Brand,
			item.Category,
			strconv.FormatFloat(item.LowestPrice, 'f', 2, 64),
			strconv.FormatInt(item.OfferCount, 10),
		})
	}
	writer.Flush()
}
