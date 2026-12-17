package worker

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestOfferEventJSON(t *testing.T) {
	input := []byte(`{"store_slug":"kaspi","product":"Phone","price":100,"currency":"KZT","product_url":"https://example.com"}`)
	var event OfferEvent
	if err := json.Unmarshal(input, &event); err != nil {
		t.Fatal(err)
	}
	if event.StoreSlug != "kaspi" || event.Product != "Phone" ||
		event.Price != 100 || event.Currency != "KZT" {
		t.Fatalf("unexpected event: %#v", event)
	}
}

func TestPriceAlertWorkerStopsOnCanceledContext(t *testing.T) {
	w := NewPriceAlertWorker(nil, "127.0.0.1:9093", "test-topic", "test-group")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() {
		done <- w.Start(ctx)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("expected graceful shutdown, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("worker did not stop after context cancellation")
	}
}
