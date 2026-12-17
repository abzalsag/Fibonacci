package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type OperationsRepository interface {
	IsAdmin(context.Context, string) (bool, error)
	Reports(context.Context, int) ([]postgres.Report, error)
	UpdateReportStatus(context.Context, string, string) error
	StoreHealth(context.Context) ([]postgres.StoreHealth, error)
	DataQuality(context.Context) (postgres.DataQuality, error)
	TrackSearch(context.Context, string, int) error
	SearchAnalytics(context.Context) (postgres.SearchAnalytics, error)
	PopularSearches(context.Context, int) ([]postgres.PopularSearch, error)
}

type OperationsService struct {
	repo OperationsRepository
}

func NewOperationsService(repo OperationsRepository) *OperationsService {
	return &OperationsService{repo: repo}
}

func (s *OperationsService) IsAdmin(ctx context.Context, userID string) (bool, error) {
	return s.repo.IsAdmin(ctx, userID)
}

func (s *OperationsService) Reports(ctx context.Context, limit int) ([]postgres.Report, error) {
	return s.repo.Reports(ctx, limit)
}

func (s *OperationsService) UpdateReportStatus(ctx context.Context, id, status string) error {
	return s.repo.UpdateReportStatus(ctx, id, status)
}

func (s *OperationsService) StoreHealth(ctx context.Context) ([]postgres.StoreHealth, error) {
	return s.repo.StoreHealth(ctx)
}

func (s *OperationsService) DataQuality(ctx context.Context) (postgres.DataQuality, error) {
	return s.repo.DataQuality(ctx)
}

func (s *OperationsService) TrackSearch(ctx context.Context, query string, count int) error {
	return s.repo.TrackSearch(ctx, query, count)
}

func (s *OperationsService) SearchAnalytics(ctx context.Context) (postgres.SearchAnalytics, error) {
	return s.repo.SearchAnalytics(ctx)
}

func (s *OperationsService) PopularSearches(ctx context.Context, limit int) ([]postgres.PopularSearch, error) {
	return s.repo.PopularSearches(ctx, limit)
}
