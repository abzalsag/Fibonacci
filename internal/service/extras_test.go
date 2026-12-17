package service

import (
	"context"
	"strings"
	"testing"
)

func TestExtrasCreateCollectionValidation(t *testing.T) {
	s := NewExtrasService(nil)
	ctx := context.Background()

	tests := []struct {
		name        string
		collection  string
		description string
		wantErr     bool
	}{
		{"empty name", "", "description", true},
		{"one character", "A", "description", true},
		{"whitespace name", "   ", "", true},
		{"name too long", strings.Repeat("A", 121), "", true},
		{"description too long", "Valid name", strings.Repeat("x", 1001), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.CreateCollection(ctx, "user-id", tt.collection, tt.description)
			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error=%v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestExtrasCreateReportValidation(t *testing.T) {
	s := NewExtrasService(nil)
	ctx := context.Background()

	tests := []struct {
		name        string
		productID   string
		storeID     string
		reportType  string
		description string
		wantErr     bool
	}{
		{"unsupported type", "product-id", "", "unknown", "description", true},
		{"missing product and store", "", "", "other", "description", true},
		{"description too short", "product-id", "", "other", "no", true},
		{"description too long", "product-id", "", "other", strings.Repeat("x", 2001), true},
		{"empty report description", "product-id", "", "wrong_price", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.CreateReport(
				ctx,
				"user-id",
				tt.productID,
				tt.storeID,
				tt.reportType,
				tt.description,
			)

			if tt.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !tt.wantErr && err == nil {
				t.Fatal("expected nil repository error")
			}
		})
	}
}
