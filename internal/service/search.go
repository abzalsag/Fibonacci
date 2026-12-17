package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

const searchCacheTTL = 30 * time.Second

type SearchRepository interface {
	Search(ctx context.Context, filters postgres.SearchFilters) ([]postgres.SearchResult, error)
}

type SearchService struct {
	repository SearchRepository
	cache      Cache
}

func NewSearchService(repository SearchRepository, caches ...Cache) *SearchService {
	s := &SearchService{repository: repository}
	if len(caches) > 0 {
		s.cache = caches[0]
	}
	return s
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

	payload, err := json.Marshal(filters)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(payload)
	key := "fibonacci:search:" + hex.EncodeToString(hash[:])

	if value, ok := cacheRead[[]postgres.SearchResult](ctx, s.cache, key); ok {
		return value, nil
	}

	value, err := s.repository.Search(ctx, filters)
	if err != nil {
		return nil, err
	}

	cacheWrite(ctx, s.cache, key, value, searchCacheTTL)
	return value, nil
}

func (s *SearchService) Invalidate(ctx context.Context) error {
	if s.cache == nil {
		return nil
	}
	return s.cache.DeletePrefix(ctx, "fibonacci:search:")
}
