package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type discoveryRepoFake struct {
	limit int
	query string
	err   error
}

func (f *discoveryRepoFake) Trending(_ context.Context, limit int) ([]postgres.TrendingProduct, error) {
	f.limit = limit
	return nil, f.err
}

func (f *discoveryRepoFake) PopularCategories(_ context.Context, limit int) ([]postgres.PopularCategory, error) {
	f.limit = limit
	return nil, f.err
}

func (f *discoveryRepoFake) Suggestions(_ context.Context, query string, limit int) ([]postgres.SearchSuggestion, error) {
	f.query = query
	f.limit = limit
	return nil, f.err
}

func (f *discoveryRepoFake) PriceDrops(_ context.Context, limit int) ([]postgres.PriceDrop, error) {
	f.limit = limit
	return nil, f.err
}

func TestDiscoveryServiceMethods(t *testing.T) {
	ctx := context.Background()
	repo := &discoveryRepoFake{}
	svc := NewDiscoveryService(repo)

	if _, err := svc.Trending(ctx, 15); err != nil || repo.limit != 15 {
		t.Fatalf("Trending: limit=%d err=%v", repo.limit, err)
	}

	if _, err := svc.PopularCategories(ctx, 20); err != nil || repo.limit != 20 {
		t.Fatalf("PopularCategories: limit=%d err=%v", repo.limit, err)
	}

	if _, err := svc.Suggestions(ctx, "iphone", 7); err != nil {
		t.Fatalf("Suggestions: %v", err)
	}
	if repo.query != "iphone" || repo.limit != 7 {
		t.Fatalf("Suggestions arguments: query=%q limit=%d", repo.query, repo.limit)
	}

	if _, err := svc.PriceDrops(ctx, 12); err != nil || repo.limit != 12 {
		t.Fatalf("PriceDrops: limit=%d err=%v", repo.limit, err)
	}
}

func TestDiscoveryServicePropagatesErrors(t *testing.T) {
	expected := errors.New("repository failure")
	repo := &discoveryRepoFake{err: expected}
	svc := NewDiscoveryService(repo)
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
	}{
		{"Trending", func() error { _, err := svc.Trending(ctx, 10); return err }},
		{"PopularCategories", func() error { _, err := svc.PopularCategories(ctx, 10); return err }},
		{"Suggestions", func() error { _, err := svc.Suggestions(ctx, "phone", 10); return err }},
		{"PriceDrops", func() error { _, err := svc.PriceDrops(ctx, 10); return err }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, expected) {
				t.Fatalf("expected repository error, got %v", err)
			}
		})
	}
}
