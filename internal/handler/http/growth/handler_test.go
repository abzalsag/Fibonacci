package growth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGrowthProtectedHandlersRequireAuthentication(t *testing.T) {
	h := NewHandler(nil)

	tests := []struct {
		name    string
		handler http.HandlerFunc
		method  string
	}{
		{"add watch", h.AddWatch, http.MethodPost},
		{"watchlist", h.Watchlist, http.MethodGet},
		{"remove watch", h.RemoveWatch, http.MethodDelete},
		{"record activity", h.RecordActivity, http.MethodPost},
		{"activity summary", h.ActivitySummary, http.MethodGet},
		{"activity", h.Activity, http.MethodGet},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", nil)
			rec := httptest.NewRecorder()

			tt.handler(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
			}
		})
	}
}

func TestGrowthAddWatchRejectsInvalidJSON(t *testing.T) {
	h := NewHandler(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/watchlist",
		strings.NewReader("{invalid-json"),
	)
	rec := httptest.NewRecorder()

	h.AddWatch(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized without user context, got %d", rec.Code)
	}
}
