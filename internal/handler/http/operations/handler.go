package operations

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.OperationsService
}

func NewHandler(service *service.OperationsService) *Handler {
	return &Handler{service: service}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handler) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}
	isAdmin, err := h.service.IsAdmin(r.Context(), userID)
	if err != nil {
		http.Error(w, "failed to verify permissions", http.StatusInternalServerError)
		return false
	}
	if !isAdmin {
		http.Error(w, "admin access required", http.StatusForbidden)
		return false
	}
	return true
}

func limit(r *http.Request, fallback int) int {
	n, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || n <= 0 {
		return fallback
	}
	if n > 100 {
		return 100
	}
	return n
}

func (h *Handler) Reports(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	items, err := h.service.Reports(r.Context(), limit(r, 50))
	if err != nil {
		http.Error(w, "failed to load reports", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) UpdateReport(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}

	id := r.PathValue("id")
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	body.Status = strings.TrimSpace(body.Status)
	switch body.Status {
	case "reviewing", "resolved", "rejected":
	default:
		http.Error(w, "invalid report status", http.StatusBadRequest)
		return
	}
	if err := h.service.UpdateReportStatus(r.Context(), id, body.Status); err != nil {
		http.Error(w, "failed to update report", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": body.Status})
}

func (h *Handler) StoreHealth(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	items, err := h.service.StoreHealth(r.Context())
	if err != nil {
		http.Error(w, "failed to load store health", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (h *Handler) DataQuality(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	result, err := h.service.DataQuality(r.Context())
	if err != nil {
		http.Error(w, "failed to calculate data quality", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) TrackSearch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Query        string `json:"query"`
		ResultsCount int    `json:"results_count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	body.Query = strings.TrimSpace(body.Query)
	if body.Query == "" || len(body.Query) > 200 || body.ResultsCount < 0 {
		http.Error(w, "invalid query or results_count", http.StatusBadRequest)
		return
	}
	if err := h.service.TrackSearch(r.Context(), body.Query, body.ResultsCount); err != nil {
		http.Error(w, "failed to track search", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "tracked"})
}

func (h *Handler) SearchAnalytics(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	result, err := h.service.SearchAnalytics(r.Context())
	if err != nil {
		http.Error(w, "failed to load search analytics", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) PopularSearches(w http.ResponseWriter, r *http.Request) {
	if !h.requireAdmin(w, r) {
		return
	}
	items, err := h.service.PopularSearches(r.Context(), limit(r, 20))
	if err != nil {
		http.Error(w, "failed to load popular searches", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
