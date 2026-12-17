package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type ActivityRepository interface {
	RecordView(ctx context.Context, userID, productID string) error
	RecentlyViewed(ctx context.Context, userID string, limit int) ([]postgres.RecentlyViewedProduct, error)
}

type ActivityService struct {
	repository ActivityRepository
}

func NewActivityService(repository ActivityRepository) *ActivityService {
	return &ActivityService{repository: repository}
}

func (s *ActivityService) RecordView(ctx context.Context, userID, productID string) error {
	return s.repository.RecordView(ctx, userID, productID)
}

func (s *ActivityService) RecentlyViewed(
	ctx context.Context,
	userID string,
	limit int,
) ([]postgres.RecentlyViewedProduct, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	return s.repository.RecentlyViewed(ctx, userID, limit)
}
