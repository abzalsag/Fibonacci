package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type DiscoveryRepository interface {
	Trending(context.Context, int) ([]postgres.TrendingProduct, error)
	PopularCategories(context.Context, int) ([]postgres.PopularCategory, error)
	Suggestions(context.Context, string, int) ([]postgres.SearchSuggestion, error)
	PriceDrops(context.Context, int) ([]postgres.PriceDrop, error)
}

type DiscoveryService struct {
	repo DiscoveryRepository
}

func NewDiscoveryService(repo DiscoveryRepository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Trending(ctx context.Context, limit int) ([]postgres.TrendingProduct, error) {
	return s.repo.Trending(ctx, limit)
}

func (s *DiscoveryService) PopularCategories(ctx context.Context, limit int) ([]postgres.PopularCategory, error) {
	return s.repo.PopularCategories(ctx, limit)
}

func (s *DiscoveryService) Suggestions(ctx context.Context, query string, limit int) ([]postgres.SearchSuggestion, error) {
	return s.repo.Suggestions(ctx, query, limit)
}

func (s *DiscoveryService) PriceDrops(ctx context.Context, limit int) ([]postgres.PriceDrop, error) {
	return s.repo.PriceDrops(ctx, limit)
}
