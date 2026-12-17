package growth

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.HandleFunc("GET /api/v1/coupons", handler.Coupons)

	mux.Handle("POST /api/v1/watchlist", protected(http.HandlerFunc(handler.AddWatch)))
	mux.Handle("GET /api/v1/watchlist", protected(http.HandlerFunc(handler.Watchlist)))
	mux.Handle("DELETE /api/v1/watchlist/{id}", protected(http.HandlerFunc(handler.RemoveWatch)))

	mux.Handle("POST /api/v1/activity/events", protected(http.HandlerFunc(handler.RecordActivity)))
	mux.Handle("GET /api/v1/activity/summary", protected(http.HandlerFunc(handler.ActivitySummary)))
	mux.Handle("GET /api/v1/activity/events", protected(http.HandlerFunc(handler.Activity)))

	mux.Handle("GET /api/v1/export/products.csv", protected(http.HandlerFunc(handler.ExportProducts)))
}
