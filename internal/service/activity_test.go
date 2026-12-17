package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type activityRepoFake struct {
	recordErr error
	listErr   error
	limit     int
	userID    string
	productID string
	items     []postgres.RecentlyViewedProduct
}

func (f *activityRepoFake) RecordView(ctx context.Context, userID, productID string) error {
	f.userID = userID
	f.productID = productID
	return f.recordErr
}

func (f *activityRepoFake) RecentlyViewed(ctx context.Context, userID string, limit int) ([]postgres.RecentlyViewedProduct, error) {
	f.userID = userID
	f.limit = limit
	return f.items, f.listErr
}

func TestActivityRecordView(t *testing.T) {
	repo := &activityRepoFake{}
	svc := NewActivityService(repo)

	err := svc.RecordView(context.Background(), "user-1", "product-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if repo.userID != "user-1" || repo.productID != "product-1" {
		t.Fatalf("unexpected repository arguments: user=%s product=%s", repo.userID, repo.productID)
	}
}

func TestActivityRecordViewError(t *testing.T) {
	expected := errors.New("database error")
	svc := NewActivityService(&activityRepoFake{recordErr: expected})

	err := svc.RecordView(context.Background(), "user-1", "product-1")
	if !errors.Is(err, expected) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestActivityRecentlyViewedLimits(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{"zero defaults to 10", 0, 10},
		{"negative defaults to 10", -5, 10},
		{"normal limit", 20, 20},
		{"maximum limit", 50, 50},
		{"over maximum is capped", 100, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &activityRepoFake{}
			svc := NewActivityService(repo)

			_, err := svc.RecentlyViewed(context.Background(), "user-1", tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if repo.limit != tt.want {
				t.Fatalf("expected limit %d, got %d", tt.want, repo.limit)
			}
		})
	}
}

func TestActivityRecentlyViewedError(t *testing.T) {
	expected := errors.New("database error")
	svc := NewActivityService(&activityRepoFake{listErr: expected})

	_, err := svc.RecentlyViewed(context.Background(), "user-1", 10)
	if !errors.Is(err, expected) {
		t.Fatalf("expected repository error, got %v", err)
	}
}
