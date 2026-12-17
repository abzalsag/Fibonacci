package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type adminRepoFake struct {
	result *postgres.AdminDashboard
	err    error
}

func (f *adminRepoFake) Dashboard(context.Context) (*postgres.AdminDashboard, error) {
	return f.result, f.err
}

func TestAdminServiceDashboard(t *testing.T) {
	want := &postgres.AdminDashboard{UserCount: 10, ProductCount: 20}
	svc := NewAdminService(&adminRepoFake{result: want})
	got, err := svc.Dashboard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got != want || got.UserCount != 10 || got.ProductCount != 20 {
		t.Fatalf("unexpected dashboard: %#v", got)
	}
}

func TestAdminServiceDashboardError(t *testing.T) {
	want := errors.New("database error")
	svc := NewAdminService(&adminRepoFake{err: want})
	_, err := svc.Dashboard(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}
