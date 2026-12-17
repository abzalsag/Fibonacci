package worker

import "testing"

func TestDecodeOfferEvent(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{"valid", `{"store_slug":"kaspi","product":"iPhone 17","price":500000}`, false},
		{"invalid JSON", `{"store_slug":`, true},
		{"missing store", `{"product":"iPhone 17","price":500000}`, true},
		{"missing product", `{"store_slug":"kaspi","price":500000}`, true},
		{"zero price", `{"store_slug":"kaspi","product":"iPhone 17","price":0}`, true},
		{"negative price", `{"store_slug":"kaspi","product":"iPhone 17","price":-1}`, true},
		{"blank store", `{"store_slug":"  ","product":"iPhone 17","price":500000}`, true},
		{"blank product", `{"store_slug":"kaspi","product":"  ","price":500000}`, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := decodeOfferEvent([]byte(tt.payload))
			if (err != nil) != tt.wantErr {
				t.Fatalf("decodeOfferEvent() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && (event.StoreSlug != "kaspi" || event.Product != "iPhone 17") {
				t.Fatalf("unexpected event: %+v", event)
			}
		})
	}
}
