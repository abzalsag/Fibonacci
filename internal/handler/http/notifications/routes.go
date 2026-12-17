package notifications

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	auth func(http.Handler) http.Handler,
) {
	mux.Handle(
		"GET /api/v1/notifications",
		auth(http.HandlerFunc(handler.List)),
	)
}
