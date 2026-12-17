package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type reviewsRepoFake struct {
	userID, productID, comment, reviewID string
	rating, limit, offset                int
	items                                []postgres.Review
	summary                              *postgres.ReviewSummary
	err                                  error
}

func (f *reviewsRepoFake) Create(ctx context.Context, userID, productID string, rating int, comment string) (*postgres.Review, error) {
	f.userID, f.productID, f.rating, f.comment = userID, productID, rating, comment
	return nil, f.err
}
func (f *reviewsRepoFake) List(ctx context.Context, productID string, limit, offset int) ([]postgres.Review, error) {
	f.productID, f.limit, f.offset = productID, limit, offset
	return f.items, f.err
}
func (f *reviewsRepoFake) Summary(ctx context.Context, productID string) (*postgres.ReviewSummary, error) {
	f.productID = productID
	return f.summary, f.err
}
func (f *reviewsRepoFake) Delete(ctx context.Context, userID, reviewID string) error {
	f.userID, f.reviewID = userID, reviewID
	return f.err
}

func TestReviewsServiceCreateValidation(t *testing.T) {
	tests := []struct {
		name      string
		rating    int
		comment   string
		wantError bool
	}{
		{"rating below range", 0, "good", true},
		{"rating above range", 6, "good", true},
		{"empty comment allowed", 5, "", false},
		{"valid rating", 1, "good", false},
		{"comment too long", 5, strings.Repeat("a", 2001), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &reviewsRepoFake{}
			svc := NewReviewsService(repo)
			_, err := svc.Create(context.Background(), "u1", "p1", tt.rating, tt.comment)
			if (err != nil) != tt.wantError {
				t.Fatalf("error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && repo.productID != "p1" {
				t.Fatal("repository was not called")
			}
		})
	}
}

func TestReviewsServiceCreateTrimsComment(t *testing.T) {
	repo := &reviewsRepoFake{}
	svc := NewReviewsService(repo)
	_, err := svc.Create(context.Background(), "u1", "p1", 5, "  great  ")
	if err != nil {
		t.Fatal(err)
	}
	if repo.comment != "great" {
		t.Fatalf("comment = %q, want great", repo.comment)
	}
}

func TestReviewsServiceListPagination(t *testing.T) {
	tests := []struct {
		limit, offset, wantLimit, wantOffset int
	}{
		{0, 0, 20, 0},
		{-1, -5, 20, 0},
		{10, 5, 10, 5},
		{150, 3, 100, 3},
	}
	for _, tt := range tests {
		repo := &reviewsRepoFake{}
		_, err := NewReviewsService(repo).List(context.Background(), "p1", tt.limit, tt.offset)
		if err != nil {
			t.Fatal(err)
		}
		if repo.limit != tt.wantLimit || repo.offset != tt.wantOffset {
			t.Fatalf("got limit=%d offset=%d", repo.limit, repo.offset)
		}
	}
}

func TestReviewsServicePropagatesErrors(t *testing.T) {
	expected := errors.New("database unavailable")
	repo := &reviewsRepoFake{err: expected}
	svc := NewReviewsService(repo)

	_, err := svc.Create(context.Background(), "u1", "p1", 5, "ok")
	if !errors.Is(err, expected) {
		t.Fatalf("Create error = %v", err)
	}
	_, err = svc.List(context.Background(), "p1", 20, 0)
	if !errors.Is(err, expected) {
		t.Fatalf("List error = %v", err)
	}
	_, err = svc.Summary(context.Background(), "p1")
	if !errors.Is(err, expected) {
		t.Fatalf("Summary error = %v", err)
	}
	if err = svc.Delete(context.Background(), "u1", "r1"); !errors.Is(err, expected) {
		t.Fatalf("Delete error = %v", err)
	}
}
