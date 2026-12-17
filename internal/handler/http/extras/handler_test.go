package extras

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProtectedHandlersRequireAuthentication(t *testing.T) {
	h := NewHandler(nil)

	tests := []struct {
		name    string
		handler http.HandlerFunc
		method  string
		path    string
	}{
		{"create collection", h.CreateCollection, http.MethodPost, "/api/v1/collections"},
		{"list collections", h.ListCollections, http.MethodGet, "/api/v1/collections"},
		{"add collection item", h.AddCollectionItem, http.MethodPost, "/api/v1/collections/1/items"},
		{"remove collection item", h.RemoveCollectionItem, http.MethodDelete, "/api/v1/collections/1/items/2"},
		{"subscribe store", h.SubscribeStore, http.MethodPost, "/api/v1/stores/1/subscribe"},
		{"unsubscribe store", h.UnsubscribeStore, http.MethodDelete, "/api/v1/stores/1/subscribe"},
		{"list subscriptions", h.ListSubscriptions, http.MethodGet, "/api/v1/store-subscriptions"},
		{"create report", h.CreateReport, http.MethodPost, "/api/v1/reports"},
		{"list reports", h.ListReports, http.MethodGet, "/api/v1/reports"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			tt.handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d; body: %s",
					http.StatusUnauthorized, rec.Code, rec.Body.String())
			}
		})
	}
}
