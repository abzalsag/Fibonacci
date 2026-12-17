package service

import (
	"context"
	"errors"
	"strings"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type ReviewsRepository interface {
	Create(context.Context, string, string, int, string) (*postgres.Review, error)
	List(context.Context, string, int, int) ([]postgres.Review, error)
	Summary(context.Context, string) (*postgres.ReviewSummary, error)
	Delete(context.Context, string, string) error
}

type ReviewsService struct {
	repo ReviewsRepository
}

func NewReviewsService(repo ReviewsRepository) *ReviewsService {
	return &ReviewsService{repo: repo}
}

func (s *ReviewsService) Create(ctx context.Context, userID, productID string, rating int, comment string) (*postgres.Review, error) {
	comment = strings.TrimSpace(comment)

	if rating < 1 || rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}
	if len(comment) > 2000 {
		return nil, errors.New("comment must not exceed 2000 characters")
	}

	return s.repo.Create(ctx, userID, productID, rating, comment)
}

func (s *ReviewsService) List(ctx context.Context, productID string, limit, offset int) ([]postgres.Review, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, productID, limit, offset)
}

func (s *ReviewsService) Summary(ctx context.Context, productID string) (*postgres.ReviewSummary, error) {
	return s.repo.Summary(ctx, productID)
}

func (s *ReviewsService) Delete(ctx context.Context, userID, reviewID string) error {
	return s.repo.Delete(ctx, userID, reviewID)
}
