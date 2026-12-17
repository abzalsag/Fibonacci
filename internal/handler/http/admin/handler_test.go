package admin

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

type adminHandlerRepoFake struct {
	result *postgres.AdminDashboard
	err    error
}

func (f *adminHandlerRepoFake) Dashboard(context.Context) (*postgres.AdminDashboard, error) {
	return f.result, f.err
}

func TestDashboardHandlerSuccess(t *testing.T) {
	svc := service.NewAdminService(&adminHandlerRepoFake{
		result: &postgres.AdminDashboard{UserCount: 12, ProductCount: 34},
	})
	h := NewHandler(svc)
	rec := httptest.NewRecorder()
	h.Dashboard(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"data_source":"database"`) ||
		!strings.Contains(rec.Body.String(), `"user_count":12`) {
		t.Fatalf("unexpected response: %s", rec.Body.String())
	}
}

func TestDashboardHandlerError(t *testing.T) {
	svc := service.NewAdminService(&adminHandlerRepoFake{err: errors.New("db error")})
	h := NewHandler(svc)
	rec := httptest.NewRecorder()
	h.Dashboard(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want 500", rec.Code)
	}
}
