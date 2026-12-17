package extras

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.HandleFunc("GET /api/v1/products/{id}/price-trends", handler.PriceTrends)

	mux.Handle("POST /api/v1/collections", protected(http.HandlerFunc(handler.CreateCollection)))
	mux.Handle("GET /api/v1/collections", protected(http.HandlerFunc(handler.ListCollections)))
	mux.Handle("POST /api/v1/collections/{id}/items", protected(http.HandlerFunc(handler.AddCollectionItem)))
	mux.Handle("DELETE /api/v1/collections/{id}/items/{product_id}", protected(http.HandlerFunc(handler.RemoveCollectionItem)))

	mux.Handle("POST /api/v1/stores/{id}/subscribe", protected(http.HandlerFunc(handler.SubscribeStore)))
	mux.Handle("DELETE /api/v1/stores/{id}/subscribe", protected(http.HandlerFunc(handler.UnsubscribeStore)))
	mux.Handle("GET /api/v1/store-subscriptions", protected(http.HandlerFunc(handler.ListSubscriptions)))

	mux.Handle("POST /api/v1/reports", protected(http.HandlerFunc(handler.CreateReport)))
	mux.Handle("GET /api/v1/reports", protected(http.HandlerFunc(handler.ListReports)))
}
