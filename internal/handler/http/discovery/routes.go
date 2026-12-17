package discovery

import "net/http"

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("GET /api/v1/discovery/trending", handler.Trending)
	mux.HandleFunc("GET /api/v1/discovery/categories", handler.PopularCategories)
	mux.HandleFunc("GET /api/v1/discovery/suggestions", handler.Suggestions)
	mux.HandleFunc("GET /api/v1/discovery/price-drops", handler.PriceDrops)
}
