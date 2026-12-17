package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type notificationsTestRepo struct {
	items  []postgres.Notification
	userID string
	limit  int
	err    error
}

func (f *notificationsTestRepo) List(_ context.Context, userID string, limit int) ([]postgres.Notification, error) {
	f.userID, f.limit = userID, limit
	return f.items, f.err
}

func TestNotificationsServiceList(t *testing.T) {
	repo := &notificationsTestRepo{
		items: []postgres.Notification{{ID: "n1", ProductID: "p1", ProductTitle: "Phone"}},
	}
	s := NewNotificationsService(repo)

	items, err := s.List(context.Background(), "u1", 25)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != "n1" {
		t.Fatalf("unexpected notifications: %#v", items)
	}
	if repo.userID != "u1" || repo.limit != 25 {
		t.Fatalf("unexpected repository args: user=%s limit=%d", repo.userID, repo.limit)
	}
}

func TestNotificationsServiceNormalizesLimit(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "zero", input: 0, want: 20},
		{name: "negative", input: -1, want: 20},
		{name: "too large", input: 101, want: 20},
		{name: "minimum", input: 1, want: 1},
		{name: "maximum", input: 100, want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &notificationsTestRepo{}
			s := NewNotificationsService(repo)

			_, err := s.List(context.Background(), "u1", tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if repo.limit != tt.want {
				t.Fatalf("limit = %d, want %d", repo.limit, tt.want)
			}
		})
	}
}

func TestNotificationsServiceRepositoryError(t *testing.T) {
	repo := &notificationsTestRepo{err: errors.New("database unavailable")}
	s := NewNotificationsService(repo)

	if _, err := s.List(context.Background(), "u1", 20); err == nil {
		t.Fatal("expected repository error")
	}
}
