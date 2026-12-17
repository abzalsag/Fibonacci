package comparison

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type comparisonHandlerRepoFake struct {
	ids []string
	err error
}

func (f *comparisonHandlerRepoFake) Compare(ctx context.Context, ids []string) ([]postgres.ProductComparison, error) {
	f.ids = ids
	return []postgres.ProductComparison{}, f.err
}

func TestComparisonHandlerSuccess(t *testing.T) {
	repo := &comparisonHandlerRepoFake{}
	handler := NewHandler(service.NewComparisonService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/compare?ids=p1,%20p2", nil)
	rec := httptest.NewRecorder()

	handler.Compare(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if len(repo.ids) != 2 || repo.ids[0] != "p1" || repo.ids[1] != "p2" {
		t.Fatalf("unexpected IDs passed to repository: %#v", repo.ids)
	}
}

func TestComparisonHandlerInvalidIDs(t *testing.T) {
	repo := &comparisonHandlerRepoFake{}
	handler := NewHandler(service.NewComparisonService(repo))

	tests := []string{
		"/api/v1/compare?ids=p1,",
		"/api/v1/compare?ids=,p2",
		"/api/v1/compare?ids=p1,,p2",
		"/api/v1/compare?ids=p1",
	}

	for _, target := range tests {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		rec := httptest.NewRecorder()
		handler.Compare(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", target, rec.Code, http.StatusBadRequest)
		}
	}
}

func TestComparisonHandlerRepositoryError(t *testing.T) {
	repo := &comparisonHandlerRepoFake{
		err: errors.New("database unavailable"),
	}
	handler := NewHandler(service.NewComparisonService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/compare?ids=p1,p2", nil)
	rec := httptest.NewRecorder()

	handler.Compare(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
