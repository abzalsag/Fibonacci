package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type searchTestRepository struct {
	results []postgres.SearchResult
	err     error
	filters postgres.SearchFilters
	calls   int
}

func (r *searchTestRepository) Search(_ context.Context, filters postgres.SearchFilters) ([]postgres.SearchResult, error) {
	r.calls++
	r.filters = filters
	return r.results, r.err
}

func TestSearchServicePassesFilters(t *testing.T) {
	repo := &searchTestRepository{
		results: []postgres.SearchResult{{ID: "p-1", Title: "iPhone"}},
	}
	filters := postgres.SearchFilters{
		Query:      "iPhone",
		CategoryID: "category-1",
		StoreID:    "store-1",
		MinPrice:   100,
		MaxPrice:   500,
		Sort:       "price_desc",
		Limit:      10,
		Offset:     5,
	}

	got, err := NewSearchService(repo).Search(context.Background(), filters)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "p-1" {
		t.Fatalf("unexpected results: %+v", got)
	}
	if repo.calls != 1 {
		t.Fatalf("repository calls = %d, want 1", repo.calls)
	}
	if repo.filters.Query != "iPhone" ||
		repo.filters.CategoryID != "category-1" ||
		repo.filters.StoreID != "store-1" ||
		repo.filters.Sort != "price_desc" {
		t.Fatalf("filters were not passed correctly: %+v", repo.filters)
	}
}

func TestSearchServiceNormalizesPagination(t *testing.T) {
	tests := []struct {
		name       string
		limit      int
		offset     int
		wantLimit  int
		wantOffset int
	}{
		{name: "default limit", limit: 0, offset: 0, wantLimit: 20, wantOffset: 0},
		{name: "negative limit", limit: -5, offset: 0, wantLimit: 20, wantOffset: 0},
		{name: "maximum limit", limit: 150, offset: 2, wantLimit: 100, wantOffset: 2},
		{name: "negative offset", limit: 10, offset: -4, wantLimit: 10, wantOffset: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &searchTestRepository{}
			_, err := NewSearchService(repo).Search(context.Background(), postgres.SearchFilters{
				Limit: tt.limit, Offset: tt.offset,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.filters.Limit != tt.wantLimit || repo.filters.Offset != tt.wantOffset {
				t.Fatalf("got pagination %d/%d, want %d/%d",
					repo.filters.Limit, repo.filters.Offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestSearchServiceRejectsInvalidPrices(t *testing.T) {
	tests := []struct {
		name    string
		min     float64
		max     float64
		wantErr string
	}{
		{name: "negative minimum", min: -1, max: 100, wantErr: "prices cannot be negative"},
		{name: "negative maximum", min: 1, max: -10, wantErr: "prices cannot be negative"},
		{name: "minimum exceeds maximum", min: 200, max: 100, wantErr: "min_price cannot exceed max_price"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &searchTestRepository{}
			_, err := NewSearchService(repo).Search(context.Background(), postgres.SearchFilters{
				MinPrice: tt.min, MaxPrice: tt.max,
			})
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("error = %v, want %q", err, tt.wantErr)
			}
			if repo.calls != 0 {
				t.Fatal("repository must not be called for invalid filters")
			}
		})
	}
}

func TestSearchServicePropagatesRepositoryError(t *testing.T) {
	expectedErr := errors.New("search database error")
	repo := &searchTestRepository{err: expectedErr}

	_, err := NewSearchService(repo).Search(context.Background(), postgres.SearchFilters{Limit: 10})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("error = %v, want %v", err, expectedErr)
	}
}
