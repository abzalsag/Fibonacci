package deals

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type dealsHandlerRepositoryFake struct {
	limit int
	err   error
}

func (f *dealsHandlerRepositoryFake) List(ctx context.Context, limit int) ([]postgres.Deal, error) {
	f.limit = limit
	return []postgres.Deal{}, f.err
}

func TestDealsHandlerListSuccess(t *testing.T) {
	repo := &dealsHandlerRepositoryFake{}
	svc := service.NewDealsService(repo)
	handler := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/deals?limit=15", nil)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if repo.limit != 15 {
		t.Fatalf("repository limit = %d, want 15", repo.limit)
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
}

func TestDealsHandlerListDefaultLimit(t *testing.T) {
	repo := &dealsHandlerRepositoryFake{}
	handler := NewHandler(service.NewDealsService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/deals", nil)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if repo.limit != 20 {
		t.Fatalf("repository limit = %d, want 20", repo.limit)
	}
}

func TestDealsHandlerListRepositoryError(t *testing.T) {
	repo := &dealsHandlerRepositoryFake{
		err: errors.New("database unavailable"),
	}
	handler := NewHandler(service.NewDealsService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/deals", nil)
	rec := httptest.NewRecorder()

	handler.List(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if rec.Body.Len() == 0 {
		t.Fatal("expected error response body")
	}
}
