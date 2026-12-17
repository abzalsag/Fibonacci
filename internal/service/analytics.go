package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type AnalyticsRepository interface {
	ProductPrices(ctx context.Context, productID string) ([]postgres.PriceAnalytics, error)
}

type AnalyticsService struct {
	repository AnalyticsRepository
}

func NewAnalyticsService(repository AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{repository: repository}
}

func (s *AnalyticsService) ProductPrices(
	ctx context.Context,
	productID string,
) ([]postgres.PriceAnalytics, error) {
	return s.repository.ProductPrices(ctx, productID)
}
