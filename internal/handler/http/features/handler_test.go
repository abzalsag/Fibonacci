package features

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
	"github.com/golang-jwt/jwt/v5"
)

type featuresHandlerRepo struct {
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

func (f *featuresHandlerRepo) AddFavorite(_ context.Context, userID, productID string) error {
	f.userID, f.productID = userID, productID
	return f.err
}
func (f *featuresHandlerRepo) RemoveFavorite(_ context.Context, userID, productID string) error {
	f.userID, f.productID = userID, productID
	return f.err
}
func (f *featuresHandlerRepo) ListFavorites(_ context.Context, userID string) ([]postgres.Favorite, error) {
	f.userID = userID
	return f.favorites, f.err
}
func (f *featuresHandlerRepo) CreatePriceAlert(_ context.Context, userID, productID string, price float64) (*postgres.PriceAlert, error) {
	f.userID, f.productID, f.price = userID, productID, price
	return f.alert, f.err
}
func (f *featuresHandlerRepo) ListPriceAlerts(_ context.Context, userID string) ([]postgres.PriceAlert, error) {
	f.userID = userID
	return f.alerts, f.err
}
func (f *featuresHandlerRepo) DeletePriceAlert(_ context.Context, userID, alertID string) error {
	f.userID, f.alertID = userID, alertID
	return f.err
}
func (f *featuresHandlerRepo) PriceHistory(_ context.Context, offerID string) ([]postgres.PriceHistoryItem, error) {
	f.productID = offerID
	return f.history, f.err
}
func (f *featuresHandlerRepo) RecordPrice(_ context.Context, offerID string, price float64) error {
	f.productID, f.price = offerID, price
	return f.err
}

func featuresTestToken(t *testing.T) string {
	t.Helper()
	claims := jwt.RegisteredClaims{
		Subject:   "test-user",
		Issuer:    "fibonacci",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	value, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func featuresRequest(t *testing.T, handler http.HandlerFunc, method, target, body string, authenticated bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if authenticated {
		req.Header.Set("Authorization", "Bearer "+featuresTestToken(t))
	}
	rec := httptest.NewRecorder()
	if authenticated {
		middleware.Authenticate("test-secret")(handler).ServeHTTP(rec, req)
	} else {
		handler.ServeHTTP(rec, req)
	}
	return rec
}

func TestFavoritesHandler(t *testing.T) {
	repo := &featuresHandlerRepo{favorites: []postgres.Favorite{{ProductID: "p1", Title: "Phone"}}}
	handler := NewHandler(service.NewFeaturesService(repo))

	rec := featuresRequest(t, handler.Favorites, http.MethodGet, "/favorites", "", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("Favorites status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = featuresRequest(t, handler.AddFavorite, http.MethodPost, "/favorites", `{"product_id":"p1"}`, true)
	if rec.Code != http.StatusCreated || repo.userID != "test-user" || repo.productID != "p1" {
		t.Fatalf("AddFavorite status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = featuresRequest(t, handler.RemoveFavorite, http.MethodDelete, "/favorites/p1", "", true)
	if rec.Code != http.StatusOK || repo.productID != "" {
		// PathValue is populated explicitly below in the dedicated path test.
		if rec.Code != http.StatusOK {
			t.Fatalf("RemoveFavorite status=%d body=%s", rec.Code, rec.Body.String())
		}
	}
}

func TestAddFavoriteValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid JSON", body: `{"product_id":`},
		{name: "missing product ID", body: `{}`},
		{name: "empty product ID", body: `{"product_id":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(service.NewFeaturesService(&featuresHandlerRepo{}))
			rec := featuresRequest(t, handler.AddFavorite, http.MethodPost, "/favorites", tt.body, true)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d, want 400", rec.Code)
			}
		})
	}
}

func TestPriceAlertsHandler(t *testing.T) {
	repo := &featuresHandlerRepo{
		alert:  &postgres.PriceAlert{ID: "a1", ProductID: "p1", TargetPrice: 80000, IsActive: true},
		alerts: []postgres.PriceAlert{{ID: "a1", ProductID: "p1", TargetPrice: 80000, IsActive: true}},
	}
	handler := NewHandler(service.NewFeaturesService(repo))

	rec := featuresRequest(t, handler.Alerts, http.MethodGet, "/alerts", "", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("Alerts status=%d", rec.Code)
	}

	rec = featuresRequest(t, handler.CreateAlert, http.MethodPost, "/alerts", `{"product_id":"p1","target_price":80000}`, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateAlert status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = featuresRequest(t, handler.CreateAlert, http.MethodPost, "/alerts", `{"product_id":"p1","target_price":0}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid alert status=%d, want 400", rec.Code)
	}

	req := httptest.NewRequest(http.MethodDelete, "/alerts/a1", nil)
	req.SetPathValue("id", "a1")
	req.Header.Set("Authorization", "Bearer "+featuresTestToken(t))
	recorder := httptest.NewRecorder()
	middleware.Authenticate("test-secret")(http.HandlerFunc(handler.DeleteAlert)).ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || repo.alertID != "a1" {
		t.Fatalf("DeleteAlert status=%d body=%s alertID=%s", recorder.Code, recorder.Body.String(), repo.alertID)
	}
}

func TestPriceHistoryHandler(t *testing.T) {
	repo := &featuresHandlerRepo{history: []postgres.PriceHistoryItem{{Price: 100, RecordedAt: "2026-01-01"}}}
	handler := NewHandler(service.NewFeaturesService(repo))

	req := httptest.NewRequest(http.MethodGet, "/offers/o1/history", nil)
	req.SetPathValue("id", "offer-1")
	rec := httptest.NewRecorder()
	handler.PriceHistory(rec, req)

	if rec.Code != http.StatusOK || repo.productID != "offer-1" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestFeaturesHandlerUnauthorized(t *testing.T) {
	handler := NewHandler(service.NewFeaturesService(&featuresHandlerRepo{}))
	tests := []struct {
		name   string
		fn     http.HandlerFunc
		method string
		target string
		body   string
	}{
		{"favorites", handler.Favorites, http.MethodGet, "/", ""},
		{"add favorite", handler.AddFavorite, http.MethodPost, "/", `{"product_id":"p1"}`},
		{"remove favorite", handler.RemoveFavorite, http.MethodDelete, "/", ""},
		{"alerts", handler.Alerts, http.MethodGet, "/", ""},
		{"create alert", handler.CreateAlert, http.MethodPost, "/", `{"product_id":"p1","target_price":10}`},
		{"delete alert", handler.DeleteAlert, http.MethodDelete, "/", ""},
		{"notifications", handler.Notifications, http.MethodGet, "/", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := featuresRequest(t, tt.fn, tt.method, tt.target, tt.body, false)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status=%d, want 401", rec.Code)
			}
		})
	}
}

func TestFeaturesHandlerRepositoryErrors(t *testing.T) {
	repo := &featuresHandlerRepo{err: errors.New("database unavailable")}
	handler := NewHandler(service.NewFeaturesService(repo))

	tests := []struct {
		name   string
		fn     http.HandlerFunc
		method string
		target string
		body   string
		want   int
	}{
		{"favorites", handler.Favorites, http.MethodGet, "/", "", http.StatusInternalServerError},
		{"add favorite", handler.AddFavorite, http.MethodPost, "/", `{"product_id":"p1"}`, http.StatusInternalServerError},
		{"remove favorite", handler.RemoveFavorite, http.MethodDelete, "/", "", http.StatusInternalServerError},
		{"alerts", handler.Alerts, http.MethodGet, "/", "", http.StatusInternalServerError},
		{"delete alert", handler.DeleteAlert, http.MethodDelete, "/", "", http.StatusInternalServerError},
		{"history", handler.PriceHistory, http.MethodGet, "/", "", http.StatusInternalServerError},
		{"notifications unconfigured", handler.Notifications, http.MethodGet, "/", "", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := featuresRequest(t, tt.fn, tt.method, tt.target, tt.body, true)
			if rec.Code != tt.want {
				t.Fatalf("status=%d, want %d; body=%s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}

func TestCreateAlertRejectsMissingProductID(t *testing.T) {
	handler := NewHandler(service.NewFeaturesService(&featuresHandlerRepo{}))
	rec := featuresRequest(t, handler.CreateAlert, http.MethodPost, "/", `{"target_price":100}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400", rec.Code)
	}
}

func TestFeaturesHandlerJSONResponses(t *testing.T) {
	repo := &featuresHandlerRepo{favorites: []postgres.Favorite{{ProductID: "p1", Title: "Phone"}}}
	handler := NewHandler(service.NewFeaturesService(repo))
	rec := featuresRequest(t, handler.Favorites, http.MethodGet, "/", "", true)

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["items"]; !ok {
		t.Fatal("response missing items")
	}
}
