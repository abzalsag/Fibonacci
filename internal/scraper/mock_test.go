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

	if len(items) != 13*50-3*7 {
		t.Fatalf("expected 629 items, got %d", len(items))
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

		if (item.CategorySlug == "shoes" || item.CategorySlug == "clothing") && (item.StoreSlug == "technodom" || item.StoreSlug == "sulpak" || item.StoreSlug == "mechta") {
			t.Errorf("unexpected offer: %s / %s", item.StoreSlug, item.Title)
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
		expected := 50
		if store == "technodom" || store == "sulpak" || store == "mechta" {
			expected -= 7
		}
		if count != expected {
			t.Errorf("store %s has %d products, expected %d", store, count, expected)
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
