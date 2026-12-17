package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type recommendationsRepoFake struct {
	userID string
	limit  int
	items  []postgres.Recommendation
	err    error
}

func (f *recommendationsRepoFake) List(ctx context.Context, userID string, limit int) ([]postgres.Recommendation, error) {
	f.userID = userID
	f.limit = limit
	return f.items, f.err
}

func TestRecommendationsServiceListLimits(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{"default", 0, 10},
		{"negative", -1, 10},
		{"normal", 20, 20},
		{"maximum", 50, 50},
		{"above maximum", 100, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &recommendationsRepoFake{}
			svc := NewRecommendationsService(repo)

			_, err := svc.List(context.Background(), "user-1", tt.input)
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if repo.limit != tt.want {
				t.Fatalf("limit = %d, want %d", repo.limit, tt.want)
			}
			if repo.userID != "user-1" {
				t.Fatalf("userID = %q, want user-1", repo.userID)
			}
		})
	}
}

func TestRecommendationsServicePropagatesError(t *testing.T) {
	expected := errors.New("database unavailable")
	repo := &recommendationsRepoFake{err: expected}
	svc := NewRecommendationsService(repo)

	_, err := svc.List(context.Background(), "user-1", 10)
	if !errors.Is(err, expected) {
		t.Fatalf("error = %v, want %v", err, expected)
	}
}
