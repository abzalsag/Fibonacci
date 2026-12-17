package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type dealsRepositoryFake struct {
	limit int
	items []postgres.Deal
	err   error
}

func (f *dealsRepositoryFake) List(ctx context.Context, limit int) ([]postgres.Deal, error) {
	f.limit = limit
	return f.items, f.err
}

func TestDealsServiceListLimits(t *testing.T) {
	tests := []struct {
		name      string
		input     int
		wantLimit int
	}{
		{name: "default limit", input: 0, wantLimit: 20},
		{name: "negative limit", input: -5, wantLimit: 20},
		{name: "normal limit", input: 10, wantLimit: 10},
		{name: "maximum limit", input: 100, wantLimit: 100},
		{name: "limit above maximum", input: 150, wantLimit: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &dealsRepositoryFake{}
			svc := NewDealsService(repo)

			_, err := svc.List(context.Background(), tt.input)
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if repo.limit != tt.wantLimit {
				t.Fatalf("repository limit = %d, want %d", repo.limit, tt.wantLimit)
			}
		})
	}
}

func TestDealsServiceListPropagatesError(t *testing.T) {
	expected := errors.New("database unavailable")
	repo := &dealsRepositoryFake{err: expected}
	svc := NewDealsService(repo)

	_, err := svc.List(context.Background(), 20)
	if !errors.Is(err, expected) {
		t.Fatalf("List() error = %v, want %v", err, expected)
	}
}

func TestDealsServiceListReturnsItems(t *testing.T) {
	repo := &dealsRepositoryFake{
		items: []postgres.Deal{},
	}
	svc := NewDealsService(repo)

	items, err := svc.List(context.Background(), 15)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if items == nil {
		t.Fatal("List() returned nil items")
	}
	if repo.limit != 15 {
		t.Fatalf("repository limit = %d, want 15", repo.limit)
	}
}
