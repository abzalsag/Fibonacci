package service

import (
	"context"
	"errors"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type FeaturesRepository interface {
	AddFavorite(context.Context, string, string) error
	RemoveFavorite(context.Context, string, string) error
	ListFavorites(context.Context, string) ([]postgres.Favorite, error)
	CreatePriceAlert(context.Context, string, string, float64) (*postgres.PriceAlert, error)
	ListPriceAlerts(context.Context, string) ([]postgres.PriceAlert, error)
	DeletePriceAlert(context.Context, string, string) error
	PriceHistory(context.Context, string) ([]postgres.PriceHistoryItem, error)
	RecordPrice(context.Context, string, float64) error
}

type FeaturesService struct {
	repo          FeaturesRepository
	notifications *postgres.NotificationsRepository
}

func NewFeaturesService(repo FeaturesRepository) *FeaturesService {
	return &FeaturesService{
		repo:          repo,
		notifications: nil,
	}
}

func (s *FeaturesService) SetNotificationsRepository(repo *postgres.NotificationsRepository) {
	s.notifications = repo
}

func (s *FeaturesService) AddFavorite(ctx context.Context, userID, productID string) error {
	return s.repo.AddFavorite(ctx, userID, productID)
}

func (s *FeaturesService) RemoveFavorite(ctx context.Context, userID, productID string) error {
	return s.repo.RemoveFavorite(ctx, userID, productID)
}

func (s *FeaturesService) Favorites(ctx context.Context, userID string) ([]postgres.Favorite, error) {
	return s.repo.ListFavorites(ctx, userID)
}

func (s *FeaturesService) CreateAlert(ctx context.Context, userID, productID string, price float64) (*postgres.PriceAlert, error) {
	if price <= 0 {
		return nil, errors.New("target price must be greater than zero")
	}
	return s.repo.CreatePriceAlert(ctx, userID, productID, price)
}

func (s *FeaturesService) Alerts(ctx context.Context, userID string) ([]postgres.PriceAlert, error) {
	return s.repo.ListPriceAlerts(ctx, userID)
}

func (s *FeaturesService) DeleteAlert(ctx context.Context, userID, alertID string) error {
	return s.repo.DeletePriceAlert(ctx, userID, alertID)
}

func (s *FeaturesService) History(ctx context.Context, offerID string) ([]postgres.PriceHistoryItem, error) {
	return s.repo.PriceHistory(ctx, offerID)
}

func (s *FeaturesService) Notifications(ctx context.Context, userID string) ([]postgres.Notification, error) {
	if s.notifications == nil {
		return nil, errors.New("notifications repository is not configured")
	}
	return s.notifications.List(ctx, userID, 100)
}
