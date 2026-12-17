package operations

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminEndpointsRejectMissingUser(t *testing.T) {
	h := NewHandler(nil)
	tests := []struct {
		name string
		call func(http.ResponseWriter, *http.Request)
	}{
		{"Reports", h.Reports},
		{"UpdateReport", h.UpdateReport},
		{"StoreHealth", h.StoreHealth},
		{"DataQuality", h.DataQuality},
		{"SearchAnalytics", h.SearchAnalytics},
		{"PopularSearches", h.PopularSearches},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			tc.call(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("got status %d, want 401", rec.Code)
			}
		})
	}
}

func TestTrackSearchValidation(t *testing.T) {
	h := NewHandler(nil)
	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{`},
		{"empty query", `{"query":"  ","results_count":1}`},
		{"negative results", `{"query":"phone","results_count":-1}`},
		{"query too long", `{"query":"` + strings.Repeat("a", 201) + `","results_count":1}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			h.TrackSearch(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("got status %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestLimit(t *testing.T) {
	tests := []struct {
		value    string
		fallback int
		want     int
	}{
		{"", 50, 50},
		{"abc", 50, 50},
		{"0", 50, 50},
		{"-2", 20, 20},
		{"10", 50, 10},
		{"101", 50, 100},
	}
	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/?limit="+tc.value, nil)
		if got := limit(req, tc.fallback); got != tc.want {
			t.Errorf("limit(%q)=%d, want %d", tc.value, got, tc.want)
		}
	}
}
