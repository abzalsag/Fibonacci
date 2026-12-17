package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type handlerDiscoveryRepo struct {
	limit int
	query string
	err   error
}

func (f *handlerDiscoveryRepo) Trending(_ context.Context, limit int) ([]postgres.TrendingProduct, error) {
	f.limit = limit
	return nil, f.err
}

func (f *handlerDiscoveryRepo) PopularCategories(_ context.Context, limit int) ([]postgres.PopularCategory, error) {
	f.limit = limit
	return nil, f.err
}

func (f *handlerDiscoveryRepo) Suggestions(_ context.Context, query string, limit int) ([]postgres.SearchSuggestion, error) {
	f.query = query
	f.limit = limit
	return nil, f.err
}

func (f *handlerDiscoveryRepo) PriceDrops(_ context.Context, limit int) ([]postgres.PriceDrop, error) {
	f.limit = limit
	return nil, f.err
}

func newTestHandler(repo *handlerDiscoveryRepo) *Handler {
	return NewHandler(service.NewDiscoveryService(repo))
}

func TestParseLimit(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		fallback int
		expected int
	}{
		{"default", "", 10, 10},
		{"invalid", "abc", 10, 10},
		{"zero", "0", 10, 10},
		{"negative", "-5", 10, 10},
		{"valid", "25", 10, 25},
		{"maximum", "100", 10, 100},
		{"over maximum", "150", 10, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?limit="+tt.value, nil)
			if got := parseLimit(req, tt.fallback); got != tt.expected {
				t.Fatalf("parseLimit() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestSuggestionsEmptyQuery(t *testing.T) {
	repo := &handlerDiscoveryRepo{}
	handler := newTestHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/?q=%20%20", nil)
	rec := httptest.NewRecorder()

	handler.Suggestions(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected content type: %s", rec.Header().Get("Content-Type"))
	}

	var body struct {
		Items []any `json:"items"`
		Total int   `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 0 || body.Total != 0 {
		t.Fatalf("expected empty result, got %+v", body)
	}
	if repo.query != "" {
		t.Fatalf("repository should not be called, query=%q", repo.query)
	}
}

func TestSuggestionsQueryTooLong(t *testing.T) {
	handler := newTestHandler(&handlerDiscoveryRepo{})
	req := httptest.NewRequest(http.MethodGet, "/?q=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", nil)
	rec := httptest.NewRecorder()

	handler.Suggestions(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestDiscoveryHandlers(t *testing.T) {
	tests := []struct {
		name string
		path string
		call func(*Handler, http.ResponseWriter, *http.Request)
		want int
	}{
		{"Trending", "/?limit=15", (*Handler).Trending, 15},
		{"PopularCategories", "/?limit=20", (*Handler).PopularCategories, 20},
		{"Suggestions", "/?q=iphone&limit=7", (*Handler).Suggestions, 7},
		{"PriceDrops", "/?limit=12", (*Handler).PriceDrops, 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &handlerDiscoveryRepo{}
			handler := newTestHandler(repo)
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			tt.call(handler, rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
			}
			if repo.limit != tt.want {
				t.Fatalf("repository limit = %d, want %d", repo.limit, tt.want)
			}
			if rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected content type: %s", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func TestDiscoveryHandlersRepositoryError(t *testing.T) {
	tests := []struct {
		name string
		call func(*Handler, http.ResponseWriter, *http.Request)
	}{
		{"Trending", (*Handler).Trending},
		{"PopularCategories", (*Handler).PopularCategories},
		{"Suggestions", (*Handler).Suggestions},
		{"PriceDrops", (*Handler).PriceDrops},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &handlerDiscoveryRepo{err: errors.New("database error")}
			handler := newTestHandler(repo)
			req := httptest.NewRequest(http.MethodGet, "/?q=phone", nil)
			rec := httptest.NewRecorder()

			tt.call(handler, rec, req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
			}
		})
	}
}
