package analytics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type analyticsHandlerRepoFake struct {
	productID string
	err       error
}

func (f *analyticsHandlerRepoFake) ProductPrices(ctx context.Context, productID string) ([]postgres.PriceAnalytics, error) {
	f.productID = productID
	return []postgres.PriceAnalytics{}, f.err
}

func TestAnalyticsHandlerProductPricesSuccess(t *testing.T) {
	repo := &analyticsHandlerRepoFake{}
	handler := NewHandler(service.NewAnalyticsService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/products/p1/prices", nil)
	req.SetPathValue("id", "p1")
	rec := httptest.NewRecorder()

	handler.ProductPrices(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if repo.productID != "p1" {
		t.Fatalf("productID = %q, want p1", repo.productID)
	}
}

func TestAnalyticsHandlerMissingProductID(t *testing.T) {
	repo := &analyticsHandlerRepoFake{}
	handler := NewHandler(service.NewAnalyticsService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/products//prices", nil)
	rec := httptest.NewRecorder()

	handler.ProductPrices(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestAnalyticsHandlerRepositoryError(t *testing.T) {
	repo := &analyticsHandlerRepoFake{err: errors.New("database unavailable")}
	handler := NewHandler(service.NewAnalyticsService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/products/p1/prices", nil)
	req.SetPathValue("id", "p1")
	rec := httptest.NewRecorder()

	handler.ProductPrices(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
