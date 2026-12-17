package qa

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/service"
)

type Handler struct {
	service *service.QAService
}

func NewHandler(s *service.QAService) *Handler {
	return &Handler{service: s}
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var request struct {
		ProductID string `json:"product_id"`
		Question  string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(request.ProductID) == "" {
		http.Error(w, "product_id is required", http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateQuestion(r.Context(), userID, request.ProductID, request.Question)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, result)
}

func (h *Handler) CreateAnswer(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var request struct {
		Answer string `json:"answer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := h.service.CreateAnswer(r.Context(), userID, r.PathValue("id"), request.Answer)
	if err != nil {
		http.Error(w, "failed to create answer", http.StatusBadRequest)
		return
	}
	respond(w, http.StatusCreated, result)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	items, err := h.service.ListByProduct(r.Context(), r.PathValue("id"), limit, offset)
	if err != nil {
		http.Error(w, "failed to load questions", http.StatusInternalServerError)
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"total": len(items),
	})
}

func (h *Handler) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.service.DeleteQuestion(r.Context(), userID, r.PathValue("id")); err != nil {
		http.Error(w, "failed to delete question", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
