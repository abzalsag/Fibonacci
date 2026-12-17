package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type DealsRepository interface {
	List(context.Context, int) ([]postgres.Deal, error)
}

type DealsService struct {
	repo DealsRepository
}

func NewDealsService(repo DealsRepository) *DealsService {
	return &DealsService{repo: repo}
}

func (s *DealsService) List(ctx context.Context, limit int) ([]postgres.Deal, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.List(ctx, limit)
}
