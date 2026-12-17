package service

import (
	"context"
	"errors"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type ComparisonRepository interface {
	Compare(ctx context.Context, ids []string) ([]postgres.ProductComparison, error)
}

type ComparisonService struct {
	repository ComparisonRepository
}

func NewComparisonService(repository ComparisonRepository) *ComparisonService {
	return &ComparisonService{repository: repository}
}

func (s *ComparisonService) Compare(
	ctx context.Context,
	ids []string,
) ([]postgres.ProductComparison, error) {
	if len(ids) < 2 {
		return nil, errors.New("at least two product IDs are required")
	}
	if len(ids) > 10 {
		return nil, errors.New("maximum 10 products can be compared")
	}

	return s.repository.Compare(ctx, ids)
}
