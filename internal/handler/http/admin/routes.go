package admin

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.Handle("GET /api/v1/admin/dashboard",
		protected(http.HandlerFunc(handler.Dashboard)),
	)
}
