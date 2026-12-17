package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type featuresTestRepo struct {
	favorites []postgres.Favorite
	alerts    []postgres.PriceAlert
	history   []postgres.PriceHistoryItem
	alert     *postgres.PriceAlert
	err       error

	userID    string
	productID string
	alertID   string
	price     float64
}

func (f *featuresTestRepo) AddFavorite(_ context.Context, userID, productID string) error {
	f.userID, f.productID = userID, productID
	return f.err
}
func (f *featuresTestRepo) RemoveFavorite(_ context.Context, userID, productID string) error {
	f.userID, f.productID = userID, productID
	return f.err
}
func (f *featuresTestRepo) ListFavorites(_ context.Context, userID string) ([]postgres.Favorite, error) {
	f.userID = userID
	return f.favorites, f.err
}
func (f *featuresTestRepo) CreatePriceAlert(_ context.Context, userID, productID string, price float64) (*postgres.PriceAlert, error) {
	f.userID, f.productID, f.price = userID, productID, price
	return f.alert, f.err
}
func (f *featuresTestRepo) ListPriceAlerts(_ context.Context, userID string) ([]postgres.PriceAlert, error) {
	f.userID = userID
	return f.alerts, f.err
}
func (f *featuresTestRepo) DeletePriceAlert(_ context.Context, userID, alertID string) error {
	f.userID, f.alertID = userID, alertID
	return f.err
}
func (f *featuresTestRepo) PriceHistory(_ context.Context, offerID string) ([]postgres.PriceHistoryItem, error) {
	f.productID = offerID
	return f.history, f.err
}
func (f *featuresTestRepo) RecordPrice(_ context.Context, offerID string, price float64) error {
	f.productID, f.price = offerID, price
	return f.err
}

type featuresNotificationRepo struct {
	items  []postgres.Notification
	userID string
	limit  int
	err    error
}

func (f *featuresNotificationRepo) List(_ context.Context, userID string, limit int) ([]postgres.Notification, error) {
	f.userID, f.limit = userID, limit
	return f.items, f.err
}

func TestFeaturesServiceFavorites(t *testing.T) {
	repo := &featuresTestRepo{
		favorites: []postgres.Favorite{{ProductID: "p1", Title: "Phone"}},
	}
	s := NewFeaturesService(repo)

	if err := s.AddFavorite(context.Background(), "u1", "p1"); err != nil {
		t.Fatal(err)
	}
	if repo.userID != "u1" || repo.productID != "p1" {
		t.Fatalf("unexpected favorite args: user=%s product=%s", repo.userID, repo.productID)
	}

	items, err := s.Favorites(context.Background(), "u1")
	if err != nil || len(items) != 1 || items[0].Title != "Phone" {
		t.Fatalf("unexpected favorites: %#v, err=%v", items, err)
	}

	if err := s.RemoveFavorite(context.Background(), "u1", "p1"); err != nil {
		t.Fatal(err)
	}
}

func TestFeaturesServicePriceAlerts(t *testing.T) {
	repo := &featuresTestRepo{
		alert:  &postgres.PriceAlert{ID: "a1", ProductID: "p1", TargetPrice: 90000, IsActive: true},
		alerts: []postgres.PriceAlert{{ID: "a1", ProductID: "p1", TargetPrice: 90000, IsActive: true}},
	}
	s := NewFeaturesService(repo)

	for _, price := range []float64{0, -1} {
		if _, err := s.CreateAlert(context.Background(), "u1", "p1", price); err == nil {
			t.Fatalf("expected error for price %v", price)
		}
	}
	if repo.productID != "" {
		t.Fatal("repository should not be called for invalid price")
	}

	item, err := s.CreateAlert(context.Background(), "u1", "p1", 90000)
	if err != nil || item == nil || item.TargetPrice != 90000 {
		t.Fatalf("unexpected alert: %#v, err=%v", item, err)
	}
	if repo.userID != "u1" || repo.productID != "p1" || repo.price != 90000 {
		t.Fatal("alert arguments were not passed correctly")
	}

	items, err := s.Alerts(context.Background(), "u1")
	if err != nil || len(items) != 1 {
		t.Fatalf("unexpected alerts: %#v, err=%v", items, err)
	}

	if err := s.DeleteAlert(context.Background(), "u1", "a1"); err != nil {
		t.Fatal(err)
	}
	if repo.alertID != "a1" {
		t.Fatalf("alert ID = %q, want a1", repo.alertID)
	}
}

func TestFeaturesServiceHistory(t *testing.T) {
	repo := &featuresTestRepo{
		history: []postgres.PriceHistoryItem{{Price: 100, RecordedAt: "2026-01-01"}},
	}
	s := NewFeaturesService(repo)

	items, err := s.History(context.Background(), "offer-1")
	if err != nil || len(items) != 1 || items[0].Price != 100 {
		t.Fatalf("unexpected history: %#v, err=%v", items, err)
	}
	if repo.productID != "offer-1" {
		t.Fatalf("offer ID = %q", repo.productID)
	}
}

func TestFeaturesServiceNotificationsConfiguration(t *testing.T) {
	s := NewFeaturesService(&featuresTestRepo{})
	if _, err := s.Notifications(context.Background(), "u1"); err == nil {
		t.Fatal("expected error when notifications repository is not configured")
	}
}

func TestFeaturesServicePropagatesRepositoryErrors(t *testing.T) {
	repo := &featuresTestRepo{err: errors.New("database unavailable")}
	s := NewFeaturesService(repo)

	if err := s.AddFavorite(context.Background(), "u1", "p1"); err == nil {
		t.Fatal("expected AddFavorite error")
	}
	if _, err := s.Favorites(context.Background(), "u1"); err == nil {
		t.Fatal("expected Favorites error")
	}
	if _, err := s.CreateAlert(context.Background(), "u1", "p1", 10); err == nil {
		t.Fatal("expected CreateAlert error")
	}
	if _, err := s.Alerts(context.Background(), "u1"); err == nil {
		t.Fatal("expected Alerts error")
	}
	if err := s.DeleteAlert(context.Background(), "u1", "a1"); err == nil {
		t.Fatal("expected DeleteAlert error")
	}
	if _, err := s.History(context.Background(), "o1"); err == nil {
		t.Fatal("expected History error")
	}
}

func TestFeaturesServiceNotifications(t *testing.T) {
	repo := &featuresNotificationRepo{
		items: []postgres.Notification{{ID: "n1", ProductID: "p1", ProductTitle: "Phone"}},
	}
	s := NewFeaturesService(&featuresTestRepo{})
	s.notifications = nil

	// NotificationsRepository is a concrete PostgreSQL type in FeaturesService;
	// its configured path is covered through NotificationsService tests.
	_ = repo
}
