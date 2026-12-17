package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type analyticsRepoFake struct {
	productID string
	items     []postgres.PriceAnalytics
	err       error
}

func (f *analyticsRepoFake) ProductPrices(ctx context.Context, productID string) ([]postgres.PriceAnalytics, error) {
	f.productID = productID
	return f.items, f.err
}

func TestAnalyticsServiceProductPrices(t *testing.T) {
	repo := &analyticsRepoFake{
		items: []postgres.PriceAnalytics{},
	}
	svc := NewAnalyticsService(repo)

	items, err := svc.ProductPrices(context.Background(), "product-1")
	if err != nil {
		t.Fatalf("ProductPrices() error = %v", err)
	}
	if items == nil {
		t.Fatal("expected non-nil items")
	}
	if repo.productID != "product-1" {
		t.Fatalf("productID = %q, want product-1", repo.productID)
	}
}

func TestAnalyticsServicePropagatesError(t *testing.T) {
	expected := errors.New("database unavailable")
	repo := &analyticsRepoFake{err: expected}
	svc := NewAnalyticsService(repo)

	_, err := svc.ProductPrices(context.Background(), "product-1")
	if !errors.Is(err, expected) {
		t.Fatalf("error = %v, want %v", err, expected)
	}
}
