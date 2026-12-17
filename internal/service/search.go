package service

import (
	"context"
	"errors"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type SearchRepository interface {
	Search(ctx context.Context, filters postgres.SearchFilters) ([]postgres.SearchResult, error)
}

type SearchService struct {
	repository SearchRepository
}

func NewSearchService(repository SearchRepository) *SearchService {
	return &SearchService{repository: repository}
}

func (s *SearchService) Search(
	ctx context.Context,
	filters postgres.SearchFilters,
) ([]postgres.SearchResult, error) {
	if filters.MinPrice < 0 || filters.MaxPrice < 0 {
		return nil, errors.New("prices cannot be negative")
	}
	if filters.MaxPrice > 0 && filters.MinPrice > filters.MaxPrice {
		return nil, errors.New("min_price cannot exceed max_price")
	}
	if filters.Limit < 1 {
		filters.Limit = 20
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	return s.repository.Search(ctx, filters)
}
