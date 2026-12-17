package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type StoreAnalyticsRepository interface {
	List(ctx context.Context) ([]postgres.StoreAnalytics, error)
}

type StoreAnalyticsService struct {
	repository StoreAnalyticsRepository
}

func NewStoreAnalyticsService(repository StoreAnalyticsRepository) *StoreAnalyticsService {
	return &StoreAnalyticsService{repository: repository}
}

func (s *StoreAnalyticsService) List(
	ctx context.Context,
) ([]postgres.StoreAnalytics, error) {
	return s.repository.List(ctx)
}
