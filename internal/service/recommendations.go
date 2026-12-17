package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type RecommendationsRepository interface {
	List(ctx context.Context, userID string, limit int) ([]postgres.Recommendation, error)
}

type RecommendationsService struct {
	repository RecommendationsRepository
}

func NewRecommendationsService(repository RecommendationsRepository) *RecommendationsService {
	return &RecommendationsService{repository: repository}
}

func (s *RecommendationsService) List(
	ctx context.Context,
	userID string,
	limit int,
) ([]postgres.Recommendation, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	return s.repository.List(ctx, userID, limit)
}
