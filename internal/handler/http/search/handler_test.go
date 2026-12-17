package search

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

type searchHandlerRepository struct {
	results []postgres.SearchResult
	err     error
	filters postgres.SearchFilters
	calls   int
}

func (r *searchHandlerRepository) Search(_ context.Context, filters postgres.SearchFilters) ([]postgres.SearchResult, error) {
	r.calls++
	r.filters = filters
	return r.results, r.err
}

func newSearchTestHandler(repo *searchHandlerRepository) *Handler {
	return NewHandler(service.NewSearchService(repo))
}

func TestSearchHandlerSuccess(t *testing.T) {
	repo := &searchHandlerRepository{
		results: []postgres.SearchResult{
			{ID: "p-1", Title: "iPhone", LowestPrice: 250000, OfferCount: 3},
		},
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet,
		"/search?q=iPhone&category_id=cat-1&store_id=store-1&min_price=100&max_price=500&sort=price_desc&limit=10&offset=5",
		nil)

	newSearchTestHandler(repo).Search(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected content type: %s", rec.Header().Get("Content-Type"))
	}
	if repo.calls != 1 {
		t.Fatalf("repository calls = %d, want 1", repo.calls)
	}
	if repo.filters.Query != "iPhone" ||
		repo.filters.CategoryID != "cat-1" ||
		repo.filters.StoreID != "store-1" ||
		repo.filters.MinPrice != 100 ||
		repo.filters.MaxPrice != 500 ||
		repo.filters.Sort != "price_desc" {
		t.Fatalf("unexpected filters: %+v", repo.filters)
	}

	var body struct {
		Items  []postgres.SearchResult `json:"items"`
		Total  int                     `json:"total"`
		Limit  int                     `json:"limit"`
		Offset int                     `json:"offset"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 1 || len(body.Items) != 1 {
		t.Fatalf("unexpected response: %+v", body)
	}
	if body.Limit != 10 || body.Offset != 5 {
		t.Fatalf("pagination = %d/%d, want 10/5", body.Limit, body.Offset)
	}
}

func TestSearchHandlerPaginationNormalization(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantLimit  int
		wantOffset int
	}{
		{name: "default", query: "", wantLimit: 20, wantOffset: 0},
		{name: "limit too large", query: "?limit=500", wantLimit: 100, wantOffset: 0},
		{name: "negative offset", query: "?limit=10&offset=-2", wantLimit: 10, wantOffset: 0},
		{name: "invalid pagination", query: "?limit=abc&offset=abc", wantLimit: 20, wantOffset: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &searchHandlerRepository{}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/search"+tt.query, nil)

			newSearchTestHandler(repo).Search(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
			}
			var body struct {
				Limit  int `json:"limit"`
				Offset int `json:"offset"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Limit != tt.wantLimit || body.Offset != tt.wantOffset {
				t.Fatalf("response pagination = %d/%d, want %d/%d",
					body.Limit, body.Offset, tt.wantLimit, tt.wantOffset)
			}
			if repo.filters.Limit != tt.wantLimit || repo.filters.Offset != tt.wantOffset {
				t.Fatalf("repository pagination = %d/%d, want %d/%d",
					repo.filters.Limit, repo.filters.Offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestSearchHandlerInvalidPrices(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{name: "invalid minimum", query: "?min_price=abc"},
		{name: "invalid maximum", query: "?max_price=abc"},
		{name: "negative minimum", query: "?min_price=-10"},
		{name: "negative maximum", query: "?max_price=-10"},
		{name: "minimum greater than maximum", query: "?min_price=500&max_price=100"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &searchHandlerRepository{}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/search"+tt.query, nil)

			newSearchTestHandler(repo).Search(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
			if repo.calls != 0 {
				t.Fatal("repository must not be called for invalid prices")
			}
		})
	}
}

func TestSearchHandlerRepositoryError(t *testing.T) {
	repo := &searchHandlerRepository{err: errors.New("database unavailable")}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/search?q=laptop", nil)

	newSearchTestHandler(repo).Search(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if repo.calls != 1 {
		t.Fatalf("repository calls = %d, want 1", repo.calls)
	}
}
