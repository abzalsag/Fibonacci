package storeanalytics

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type analyticsHandlerRepoFake struct {
	items []postgres.StoreAnalytics
	err   error
}

func (f *analyticsHandlerRepoFake) List(context.Context) ([]postgres.StoreAnalytics, error) {
	return f.items, f.err
}

func TestListHandlerSuccess(t *testing.T) {
	svc := service.NewStoreAnalyticsService(&analyticsHandlerRepoFake{
		items: []postgres.StoreAnalytics{{StoreName: "Kaspi", OfferCount: 5}},
	})
	h := NewHandler(svc)
	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"total":1`) ||
		!strings.Contains(rec.Body.String(), `"store_name":"Kaspi"`) {
		t.Fatalf("unexpected response: %s", rec.Body.String())
	}
}

func TestListHandlerError(t *testing.T) {
	svc := service.NewStoreAnalyticsService(&analyticsHandlerRepoFake{err: errors.New("db error")})
	h := NewHandler(svc)
	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want 500", rec.Code)
	}
}
