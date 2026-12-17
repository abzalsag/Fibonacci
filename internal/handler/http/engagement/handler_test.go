package engagement

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEngagementProtectedHandlersRequireAuthentication(t *testing.T) {
	h := NewHandler(nil)

	tests := []struct {
		name    string
		handler http.HandlerFunc
		method  string
	}{
		{"redeem coupon", h.RedeemCoupon, http.MethodPost},
		{"get preferences", h.GetPreferences, http.MethodGet},
		{"update preferences", h.UpdatePreferences, http.MethodPut},
		{"create saved search", h.CreateSavedSearch, http.MethodPost},
		{"list saved searches", h.ListSavedSearches, http.MethodGet},
		{"delete saved search", h.DeleteSavedSearch, http.MethodDelete},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", nil)
			rec := httptest.NewRecorder()

			tt.handler(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected %d, got %d", http.StatusUnauthorized, rec.Code)
			}
		})
	}
}
