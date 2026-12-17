package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type comparisonRepoFake struct {
	ids   []string
	items []postgres.ProductComparison
	err   error
}

func (f *comparisonRepoFake) Compare(ctx context.Context, ids []string) ([]postgres.ProductComparison, error) {
	f.ids = ids
	return f.items, f.err
}

func TestComparisonServiceValidIDs(t *testing.T) {
	tests := []struct {
		name string
		ids  []string
	}{
		{"two products", []string{"p1", "p2"}},
		{"multiple products", []string{"p1", "p2", "p3"}},
		{"ten products", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &comparisonRepoFake{
				items: []postgres.ProductComparison{},
			}
			svc := NewComparisonService(repo)

			_, err := svc.Compare(context.Background(), tt.ids)
			if err != nil {
				t.Fatalf("Compare() error = %v", err)
			}
			if len(repo.ids) != len(tt.ids) {
				t.Fatalf("repository received %d IDs, want %d", len(repo.ids), len(tt.ids))
			}
		})
	}
}

func TestComparisonServiceRejectsInvalidCount(t *testing.T) {
	tests := []struct {
		name string
		ids  []string
	}{
		{"empty", nil},
		{"one product", []string{"p1"}},
		{"eleven products", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &comparisonRepoFake{}
			svc := NewComparisonService(repo)

			_, err := svc.Compare(context.Background(), tt.ids)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if repo.ids != nil {
				t.Fatal("repository should not be called")
			}
		})
	}
}

func TestComparisonServicePropagatesError(t *testing.T) {
	expected := errors.New("database unavailable")
	repo := &comparisonRepoFake{err: expected}
	svc := NewComparisonService(repo)

	_, err := svc.Compare(context.Background(), []string{"p1", "p2"})
	if !errors.Is(err, expected) {
		t.Fatalf("error = %v, want %v", err, expected)
	}
}
