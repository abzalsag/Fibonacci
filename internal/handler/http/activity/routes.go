package activity

import (
	"net/http"
)

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.Handle(
		"POST /api/v1/activity/views/{product_id}",
		protected(http.HandlerFunc(handler.RecordView)),
	)
	mux.Handle(
		"GET /api/v1/activity/recently-viewed",
		protected(http.HandlerFunc(handler.RecentlyViewed)),
	)
}
