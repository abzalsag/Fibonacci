package features

import (
	"net/http"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/service"
)

func RegisterRoutes(mux *http.ServeMux, svc *service.FeaturesService, auth func(http.Handler) http.Handler) {
	h := NewHandler(svc)

	mux.Handle("GET /api/v1/favorites", auth(http.HandlerFunc(h.Favorites)))
	mux.Handle("POST /api/v1/favorites", auth(http.HandlerFunc(h.AddFavorite)))
	mux.Handle("DELETE /api/v1/favorites/{id}", auth(http.HandlerFunc(h.RemoveFavorite)))

	mux.Handle("GET /api/v1/alerts", auth(http.HandlerFunc(h.Alerts)))
	mux.Handle("POST /api/v1/alerts", auth(http.HandlerFunc(h.CreateAlert)))
	mux.Handle("DELETE /api/v1/alerts/{id}", auth(http.HandlerFunc(h.DeleteAlert)))

	mux.HandleFunc("GET /api/v1/offers/{id}/history", h.PriceHistory)

	_ = middleware.UserIDFromContext
}
