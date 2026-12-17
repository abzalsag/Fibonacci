package service

import (
	"context"
	"errors"
	"strings"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type ExtrasService struct {
	repo *postgres.ExtrasRepository
}

func NewExtrasService(repo *postgres.ExtrasRepository) *ExtrasService {
	return &ExtrasService{repo: repo}
}

func (s *ExtrasService) PriceTrends(ctx context.Context, productID string, days int) ([]postgres.PriceTrend, error) {
	if days <= 0 {
		days = 30
	}
	if days > 365 {
		days = 365
	}
	return s.repo.PriceTrends(ctx, productID, days)
}

func (s *ExtrasService) CreateCollection(ctx context.Context, userID, name, description string) (*postgres.Collection, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if len(name) < 2 || len(name) > 120 {
		return nil, errors.New("collection name must contain 2 to 120 characters")
	}
	if len(description) > 1000 {
		return nil, errors.New("description is too long")
	}
	return s.repo.CreateCollection(ctx, userID, name, description)
}

func (s *ExtrasService) ListCollections(ctx context.Context, userID string) ([]postgres.Collection, error) {
	return s.repo.ListCollections(ctx, userID)
}

func (s *ExtrasService) AddCollectionItem(ctx context.Context, userID, collectionID, productID string) error {
	return s.repo.AddCollectionItem(ctx, userID, collectionID, productID)
}

func (s *ExtrasService) RemoveCollectionItem(ctx context.Context, userID, collectionID, productID string) error {
	return s.repo.RemoveCollectionItem(ctx, userID, collectionID, productID)
}

func (s *ExtrasService) SubscribeStore(ctx context.Context, userID, storeID string) error {
	return s.repo.SubscribeStore(ctx, userID, storeID)
}

func (s *ExtrasService) UnsubscribeStore(ctx context.Context, userID, storeID string) error {
	return s.repo.UnsubscribeStore(ctx, userID, storeID)
}

func (s *ExtrasService) ListSubscriptions(ctx context.Context, userID string) ([]postgres.StoreSubscription, error) {
	return s.repo.ListSubscriptions(ctx, userID)
}

func (s *ExtrasService) CreateReport(
	ctx context.Context,
	userID, productID, storeID, reportType, description string,
) (*postgres.ProductReport, error) {
	reportType = strings.TrimSpace(reportType)
	description = strings.TrimSpace(description)

	allowed := map[string]bool{
		"wrong_price":    true,
		"broken_link":    true,
		"fake_product":   true,
		"incorrect_info": true,
		"other":          true,
	}
	if !allowed[reportType] {
		return nil, errors.New("unsupported report type")
	}
	if (productID == "" && storeID == "") || len(description) < 5 || len(description) > 2000 {
		return nil, errors.New("provide a product or store and a description between 5 and 2000 characters")
	}
	return s.repo.CreateReport(ctx, userID, productID, storeID, reportType, description)
}

func (s *ExtrasService) ListReports(ctx context.Context, userID string) ([]postgres.ProductReport, error) {
	return s.repo.ListReports(ctx, userID)
}
