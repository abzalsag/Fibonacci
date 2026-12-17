package engagement

import "net/http"

func RegisterRoutes(
	mux *http.ServeMux,
	handler *Handler,
	protected func(http.Handler) http.Handler,
) {
	mux.Handle("POST /api/v1/coupons/redeem", protected(http.HandlerFunc(handler.RedeemCoupon)))
	mux.Handle("GET /api/v1/users/me/preferences", protected(http.HandlerFunc(handler.GetPreferences)))
	mux.Handle("PUT /api/v1/users/me/preferences", protected(http.HandlerFunc(handler.UpdatePreferences)))
	mux.Handle("POST /api/v1/saved-searches", protected(http.HandlerFunc(handler.CreateSavedSearch)))
	mux.Handle("GET /api/v1/saved-searches", protected(http.HandlerFunc(handler.ListSavedSearches)))
	mux.Handle("DELETE /api/v1/saved-searches/{id}", protected(http.HandlerFunc(handler.DeleteSavedSearch)))
}
