package service

import (
	"context"
	"testing"
)

func TestGrowthAddWatchValidation(t *testing.T) {
	s := NewGrowthService(nil)

	tests := []struct {
		name      string
		productID string
		target    float64
		wantErr   string
	}{
		{
			name:      "empty product id",
			productID: " ",
			target:    100,
			wantErr:   "product_id is required",
		},
		{
			name:      "negative target price",
			productID: "product-1",
			target:    -1,
			wantErr:   "target_price cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.AddWatch(context.Background(), "user-1", tt.productID, tt.target)
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("expected error %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestGrowthRecordActivityValidation(t *testing.T) {
	s := NewGrowthService(nil)

	tests := []struct {
		name       string
		eventType  string
		entityType string
		entityID   string
		wantErr    string
	}{
		{
			name:      "unsupported event",
			eventType: "download",
			wantErr:   "unsupported event_type",
		},
		{
			name:      "empty event",
			eventType: "",
			wantErr:   "unsupported event_type",
		},
		{
			name:      "entity id without entity type",
			eventType: "view",
			entityID:  "product-1",
			wantErr:   "entity_type is required when entity_id is provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.RecordActivity(
				context.Background(),
				"user-1",
				tt.eventType,
				tt.entityType,
				tt.entityID,
			)
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("expected error %q, got %v", tt.wantErr, err)
			}
		})
	}
}
