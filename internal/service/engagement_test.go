package service

import (
	"context"
	"encoding/json"
	"testing"
)

func TestEngagementCreateSavedSearchValidation(t *testing.T) {
	s := NewEngagementService(nil)

	tests := []struct {
		name    string
		title   string
		query   string
		filters json.RawMessage
	}{
		{
			name:  "empty name",
			query: "iphone",
		},
		{
			name:  "empty query",
			title: "Phones",
		},
		{
			name:    "invalid filters JSON",
			title:   "Phones",
			query:   "iphone",
			filters: json.RawMessage(`{invalid}`),
		},
		{
			name:  "name too long",
			title: string(make([]byte, 121)),
			query: "iphone",
		},
		{
			name:  "query too long",
			title: "Phones",
			query: string(make([]byte, 501)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.CreateSavedSearch(
				context.Background(),
				"user-1",
				tt.title,
				tt.query,
				tt.filters,
			)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if err.Error() != "invalid saved search name or query" &&
				err.Error() != "invalid filters JSON" {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
