package reviews

import (
	"net/http"
)

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.Handle("POST /api/v1/reviews", protected(http.HandlerFunc(handler.Create)))
	mux.HandleFunc("GET /api/v1/products/{id}/reviews", handler.List)
	mux.Handle("DELETE /api/v1/reviews/{id}", protected(http.HandlerFunc(handler.Delete)))
}
