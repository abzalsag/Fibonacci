package service

import (
	"context"
	"errors"
	"strings"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type GrowthService struct {
	repo *postgres.GrowthRepository
}

func NewGrowthService(repo *postgres.GrowthRepository) *GrowthService {
	return &GrowthService{repo: repo}
}

func (s *GrowthService) Coupons(ctx context.Context, limit int) ([]postgres.Coupon, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListCoupons(ctx, limit)
}

func (s *GrowthService) AddWatch(ctx context.Context, userID, productID string, target float64) error {
	if strings.TrimSpace(productID) == "" {
		return errors.New("product_id is required")
	}
	if target < 0 {
		return errors.New("target_price cannot be negative")
	}
	return s.repo.AddWatch(ctx, userID, productID, target)
}

func (s *GrowthService) Watchlist(ctx context.Context, userID string) ([]postgres.WatchItem, error) {
	return s.repo.ListWatchlist(ctx, userID)
}

func (s *GrowthService) RemoveWatch(ctx context.Context, userID, productID string) error {
	return s.repo.RemoveWatch(ctx, userID, productID)
}

func (s *GrowthService) RecordActivity(ctx context.Context, userID, eventType, entityType, entityID string) error {
	allowed := map[string]bool{
		"view":     true,
		"search":   true,
		"favorite": true,
		"compare":  true,
		"click":    true,
	}
	if !allowed[eventType] {
		return errors.New("unsupported event_type")
	}
	if entityID != "" && entityType == "" {
		return errors.New("entity_type is required when entity_id is provided")
	}
	return s.repo.RecordActivity(ctx, userID, eventType, entityType, entityID)
}

func (s *GrowthService) ActivitySummary(ctx context.Context, userID string) (*postgres.ActivitySummary, error) {
	return s.repo.ActivitySummary(ctx, userID)
}

func (s *GrowthService) Activity(ctx context.Context, userID string, limit int) ([]postgres.ActivityEvent, error) {
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListActivity(ctx, userID, limit)
}

func (s *GrowthService) ExportProducts(ctx context.Context) ([]postgres.ExportProduct, error) {
	return s.repo.ExportProducts(ctx)
}
