package scraper

import (
	"context"
	"testing"
)

func TestMockGeneratorGenerate(t *testing.T) {
	generator := NewMockGenerator()

	items, err := generator.Generate(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(items) != 13*50 {
		t.Fatalf("expected 650 items, got %d", len(items))
	}

	stores := make(map[string]int)
	products := make(map[string]bool)

	for _, item := range items {
		if item.StoreSlug == "" || item.Title == "" {
			t.Fatalf("missing store or title: %#v", item)
		}
		if item.Price <= 0 {
			t.Fatalf("invalid price: %v", item.Price)
		}
		if item.Currency != "KZT" {
			t.Fatalf("unexpected currency: %s", item.Currency)
		}
		if item.Attributes["source"] != "mock" {
			t.Fatalf("unexpected source: %#v", item.Attributes)
		}

		stores[item.StoreSlug]++
		products[item.Title] = true
	}

	if len(stores) != 13 {
		t.Fatalf("expected 13 stores, got %d", len(stores))
	}

	if len(products) != 50 {
		t.Fatalf("expected 50 products, got %d", len(products))
	}

	for store, count := range stores {
		if count != 50 {
			t.Errorf("store %s has %d products, expected 50", store, count)
		}
	}
}

func TestMockGeneratorRespectsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewMockGenerator().Generate(ctx)
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
