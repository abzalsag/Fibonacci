package scraper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFeedClientFetchSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method=%s", r.Method)
		}
		if r.Header.Get("Accept") != "application/json" {
			t.Errorf("unexpected Accept header")
		}
		if r.Header.Get("User-Agent") != "Fibonacci-Price-Aggregator/1.0" {
			t.Errorf("unexpected User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"store_slug":"kaspi","title":"Phone","price":100}]`))
	}))
	defer server.Close()

	items, err := NewFeedClient().Fetch(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].StoreSlug != "kaspi" ||
		items[0].Title != "Phone" || items[0].Price != 100 {
		t.Fatalf("unexpected products: %#v", items)
	}
}

func TestFeedClientFetchHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	_, err := NewFeedClient().Fetch(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("expected HTTP 503 error, got %v", err)
	}
}

func TestFeedClientFetchInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer server.Close()

	_, err := NewFeedClient().Fetch(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "decode feed") {
		t.Fatalf("expected decode error, got %v", err)
	}
}

func TestFeedClientFetchInvalidURL(t *testing.T) {
	_, err := NewFeedClient().Fetch(context.Background(), "://bad-url")
	if err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestIngestionRejectsInvalidItemsBeforeDatabase(t *testing.T) {
	ingestion := NewIngestion(nil, nil)
	tests := []struct {
		name string
		item FeedProduct
	}{
		{"empty title", FeedProduct{StoreSlug: "kaspi", Price: 10, ProductURL: "https://example.com"}},
		{"zero price", FeedProduct{StoreSlug: "kaspi", Title: "Phone", ProductURL: "https://example.com"}},
		{"negative price", FeedProduct{StoreSlug: "kaspi", Title: "Phone", Price: -1, ProductURL: "https://example.com"}},
		{"empty URL", FeedProduct{StoreSlug: "kaspi", Title: "Phone", Price: 10}},
		{"empty store", FeedProduct{Title: "Phone", Price: 10, ProductURL: "https://example.com"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := ingestion.Save(context.Background(), tc.item); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestFeedProductJSON(t *testing.T) {
	payload := `{"store_slug":"kaspi","title":"Phone","price":100,"currency":"KZT"}`
	var item FeedProduct
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		t.Fatal(err)
	}
	if item.StoreSlug != "kaspi" || item.Price != 100 || item.Currency != "KZT" {
		t.Fatalf("unexpected item: %#v", item)
	}
}
