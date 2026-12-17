package operations

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.Handle("GET /api/v1/admin/reports", protected(http.HandlerFunc(handler.Reports)))
	mux.Handle("PATCH /api/v1/admin/reports/{id}", protected(http.HandlerFunc(handler.UpdateReport)))
	mux.Handle("GET /api/v1/admin/store-health", protected(http.HandlerFunc(handler.StoreHealth)))
	mux.Handle("GET /api/v1/admin/data-quality", protected(http.HandlerFunc(handler.DataQuality)))
	mux.Handle("GET /api/v1/admin/search-analytics", protected(http.HandlerFunc(handler.SearchAnalytics)))
	mux.Handle("GET /api/v1/admin/popular-searches", protected(http.HandlerFunc(handler.PopularSearches)))
	mux.HandleFunc("POST /api/v1/search/track", handler.TrackSearch)
}
