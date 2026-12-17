package extras

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.ExtrasService
}

func NewHandler(s *service.ExtrasService) *Handler {
	return &Handler{service: s}
}

func userID(r *http.Request) (string, bool) {
	return middleware.UserIDFromContext(r.Context())
}

func respond(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func decode(r *http.Request, target interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func (h *Handler) PriceTrends(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	items, err := h.service.PriceTrends(r.Context(), r.PathValue("id"), days)
	if err != nil {
		http.Error(w, "failed to load price trends", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"total": len(items),
	})
}

func (h *Handler) CreateCollection(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.service.CreateCollection(r.Context(), uid, req.Name, req.Description)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, item)
}

func (h *Handler) ListCollections(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	items, err := h.service.ListCollections(r.Context(), uid)
	if err != nil {
		http.Error(w, "failed to load collections", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"items": items, "total": len(items)})
}

func (h *Handler) AddCollectionItem(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		ProductID string `json:"product_id"`
	}
	if err := decode(r, &req); err != nil || req.ProductID == "" {
		http.Error(w, "product_id is required", http.StatusBadRequest)
		return
	}
	if err := h.service.AddCollectionItem(r.Context(), uid, r.PathValue("id"), req.ProductID); err != nil {
		http.Error(w, "failed to add product", http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, map[string]string{"status": "added"})
}

func (h *Handler) RemoveCollectionItem(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.service.RemoveCollectionItem(r.Context(), uid, r.PathValue("id"), r.PathValue("product_id")); err != nil {
		http.Error(w, "failed to remove product", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SubscribeStore(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.service.SubscribeStore(r.Context(), uid, r.PathValue("id")); err != nil {
		http.Error(w, "failed to subscribe to store", http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, map[string]string{"status": "subscribed"})
}

func (h *Handler) UnsubscribeStore(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := h.service.UnsubscribeStore(r.Context(), uid, r.PathValue("id")); err != nil {
		http.Error(w, "failed to unsubscribe", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	items, err := h.service.ListSubscriptions(r.Context(), uid)
	if err != nil {
		http.Error(w, "failed to load subscriptions", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"items": items, "total": len(items)})
}

func (h *Handler) CreateReport(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		ProductID   string `json:"product_id"`
		StoreID     string `json:"store_id"`
		ReportType  string `json:"report_type"`
		Description string `json:"description"`
	}
	if err := decode(r, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.service.CreateReport(
		r.Context(), uid, req.ProductID, req.StoreID, req.ReportType, req.Description,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, item)
}

func (h *Handler) ListReports(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	items, err := h.service.ListReports(r.Context(), uid)
	if err != nil {
		http.Error(w, "failed to load reports", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"items": items, "total": len(items)})
}
