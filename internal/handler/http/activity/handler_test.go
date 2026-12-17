package activity

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abzalsag/fibonacci/internal/handler/http/middleware"
	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
	"github.com/golang-jwt/jwt/v5"
)

type activityHandlerRepoFake struct {
	recordErr error
	listErr   error
	items     []postgres.RecentlyViewedProduct
}

func (f *activityHandlerRepoFake) RecordView(ctx context.Context, userID, productID string) error {
	return f.recordErr
}

func (f *activityHandlerRepoFake) RecentlyViewed(ctx context.Context, userID string, limit int) ([]postgres.RecentlyViewedProduct, error) {
	return f.items, f.listErr
}

func newActivityHandler(recordErr, listErr error) *Handler {
	repo := &activityHandlerRepoFake{
		recordErr: recordErr,
		listErr:   listErr,
		items:     []postgres.RecentlyViewedProduct{},
	}
	return NewHandler(service.NewActivityService(repo))
}

func withActivityAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := jwt.RegisteredClaims{
			Subject:   "test-user",
			Issuer:    "fibonacci",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte("test-secret"))
		if err != nil {
			http.Error(w, "token error", http.StatusInternalServerError)
			return
		}

		r.Header.Set("Authorization", "Bearer "+signed)
		middleware.Authenticate("test-secret")(handler).ServeHTTP(w, r)
	}
}

func TestRecordViewUnauthorized(t *testing.T) {
	h := newActivityHandler(nil, nil)
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.SetPathValue("product_id", "product-1")
	rec := httptest.NewRecorder()

	h.RecordView(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRecordViewSuccess(t *testing.T) {
	h := newActivityHandler(nil, nil)
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.SetPathValue("product_id", "product-1")
	rec := httptest.NewRecorder()

	withActivityAuth(h.RecordView)(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestRecordViewRepositoryError(t *testing.T) {
	h := newActivityHandler(errors.New("database error"), nil)
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.SetPathValue("product_id", "product-1")
	rec := httptest.NewRecorder()

	withActivityAuth(h.RecordView)(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestRecentlyViewedUnauthorized(t *testing.T) {
	h := newActivityHandler(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	h.RecentlyViewed(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRecentlyViewedSuccess(t *testing.T) {
	h := newActivityHandler(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/?limit=10", nil)
	rec := httptest.NewRecorder()

	withActivityAuth(h.RecentlyViewed)(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected application/json, got %s", rec.Header().Get("Content-Type"))
	}
}

func TestRecentlyViewedRepositoryError(t *testing.T) {
	h := newActivityHandler(nil, errors.New("database error"))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	withActivityAuth(h.RecentlyViewed)(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
