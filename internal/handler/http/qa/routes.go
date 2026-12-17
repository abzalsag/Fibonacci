package qa

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.Handle("POST /api/v1/questions", protected(http.HandlerFunc(handler.CreateQuestion)))
	mux.Handle("POST /api/v1/questions/{id}/answers", protected(http.HandlerFunc(handler.CreateAnswer)))
	mux.HandleFunc("GET /api/v1/products/{id}/questions", handler.List)
	mux.Handle("DELETE /api/v1/questions/{id}", protected(http.HandlerFunc(handler.DeleteQuestion)))
}
