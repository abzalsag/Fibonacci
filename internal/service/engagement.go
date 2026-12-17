package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type EngagementService struct {
	repo *postgres.EngagementRepository
}

func NewEngagementService(repo *postgres.EngagementRepository) *EngagementService {
	return &EngagementService{repo: repo}
}

func (s *EngagementService) RedeemCoupon(ctx context.Context, userID, code string) (postgres.CouponRedemption, error) {
	return s.repo.RedeemCoupon(ctx, userID, strings.TrimSpace(code))
}

func (s *EngagementService) Preferences(ctx context.Context, userID string) (postgres.UserPreferences, error) {
	return s.repo.Preferences(ctx, userID)
}

func (s *EngagementService) UpdatePreferences(ctx context.Context, userID string, p postgres.UserPreferences) error {
	return s.repo.UpdatePreferences(ctx, userID, p)
}

func (s *EngagementService) CreateSavedSearch(ctx context.Context, userID, name, query string, filters json.RawMessage) (postgres.SavedSearch, error) {
	name = strings.TrimSpace(name)
	query = strings.TrimSpace(query)
	if name == "" || len(name) > 120 || query == "" || len(query) > 500 {
		return postgres.SavedSearch{}, errors.New("invalid saved search name or query")
	}
	if len(filters) > 0 && !json.Valid(filters) {
		return postgres.SavedSearch{}, errors.New("invalid filters JSON")
	}
	return s.repo.CreateSavedSearch(ctx, userID, name, query, filters)
}

func (s *EngagementService) ListSavedSearches(ctx context.Context, userID string) ([]postgres.SavedSearch, error) {
	return s.repo.ListSavedSearches(ctx, userID)
}

func (s *EngagementService) DeleteSavedSearch(ctx context.Context, userID, id string) (bool, error) {
	return s.repo.DeleteSavedSearch(ctx, userID, id)
}
