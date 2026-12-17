package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type operationsRepoFake struct {
	isAdmin     bool
	reports     []postgres.Report
	storeHealth []postgres.StoreHealth
	dataQuality postgres.DataQuality
	searchStats postgres.SearchAnalytics
	popular     []postgres.PopularSearch
	err         error
	gotUserID   string
	gotLimit    int
	gotID       string
	gotStatus   string
	gotQuery    string
	gotCount    int
}

func (f *operationsRepoFake) IsAdmin(_ context.Context, id string) (bool, error) {
	f.gotUserID = id
	return f.isAdmin, f.err
}
func (f *operationsRepoFake) Reports(_ context.Context, n int) ([]postgres.Report, error) {
	f.gotLimit = n
	return f.reports, f.err
}
func (f *operationsRepoFake) UpdateReportStatus(_ context.Context, id, status string) error {
	f.gotID, f.gotStatus = id, status
	return f.err
}
func (f *operationsRepoFake) StoreHealth(context.Context) ([]postgres.StoreHealth, error) {
	return f.storeHealth, f.err
}
func (f *operationsRepoFake) DataQuality(context.Context) (postgres.DataQuality, error) {
	return f.dataQuality, f.err
}
func (f *operationsRepoFake) TrackSearch(_ context.Context, q string, n int) error {
	f.gotQuery, f.gotCount = q, n
	return f.err
}
func (f *operationsRepoFake) SearchAnalytics(context.Context) (postgres.SearchAnalytics, error) {
	return f.searchStats, f.err
}
func (f *operationsRepoFake) PopularSearches(_ context.Context, n int) ([]postgres.PopularSearch, error) {
	f.gotLimit = n
	return f.popular, f.err
}

func TestOperationsServiceDelegates(t *testing.T) {
	ctx := context.Background()
	repo := &operationsRepoFake{
		isAdmin:     true,
		reports:     []postgres.Report{{ID: "r1"}},
		storeHealth: []postgres.StoreHealth{{ID: "s1"}},
		dataQuality: postgres.DataQuality{TotalProducts: 10},
		searchStats: postgres.SearchAnalytics{TotalSearches: 5},
		popular:     []postgres.PopularSearch{{Query: "phone", Count: 3}},
	}
	svc := NewOperationsService(repo)

	ok, err := svc.IsAdmin(ctx, "user-1")
	if err != nil || !ok || repo.gotUserID != "user-1" {
		t.Fatalf("IsAdmin: ok=%v err=%v user=%q", ok, err, repo.gotUserID)
	}
	reports, err := svc.Reports(ctx, 25)
	if err != nil || len(reports) != 1 || repo.gotLimit != 25 {
		t.Fatalf("Reports: %#v err=%v", reports, err)
	}
	if err := svc.UpdateReportStatus(ctx, "report-1", "resolved"); err != nil {
		t.Fatal(err)
	}
	if repo.gotID != "report-1" || repo.gotStatus != "resolved" {
		t.Fatalf("unexpected update args: %q %q", repo.gotID, repo.gotStatus)
	}
	health, err := svc.StoreHealth(ctx)
	if err != nil || len(health) != 1 {
		t.Fatalf("StoreHealth: %#v err=%v", health, err)
	}
	quality, err := svc.DataQuality(ctx)
	if err != nil || quality.TotalProducts != 10 {
		t.Fatalf("DataQuality: %#v err=%v", quality, err)
	}
	if err := svc.TrackSearch(ctx, "phone", 7); err != nil {
		t.Fatal(err)
	}
	if repo.gotQuery != "phone" || repo.gotCount != 7 {
		t.Fatalf("unexpected search args: %q %d", repo.gotQuery, repo.gotCount)
	}
	stats, err := svc.SearchAnalytics(ctx)
	if err != nil || stats.TotalSearches != 5 {
		t.Fatalf("SearchAnalytics: %#v err=%v", stats, err)
	}
	popular, err := svc.PopularSearches(ctx, 10)
	if err != nil || len(popular) != 1 || repo.gotLimit != 10 {
		t.Fatalf("PopularSearches: %#v err=%v", popular, err)
	}
}

func TestOperationsServicePropagatesErrors(t *testing.T) {
	want := errors.New("repository failure")
	svc := NewOperationsService(&operationsRepoFake{err: want})
	ctx := context.Background()

	checks := []struct {
		name string
		call func() error
	}{
		{"IsAdmin", func() error { _, e := svc.IsAdmin(ctx, "u"); return e }},
		{"Reports", func() error { _, e := svc.Reports(ctx, 5); return e }},
		{"UpdateReportStatus", func() error { return svc.UpdateReportStatus(ctx, "r", "resolved") }},
		{"StoreHealth", func() error { _, e := svc.StoreHealth(ctx); return e }},
		{"DataQuality", func() error { _, e := svc.DataQuality(ctx); return e }},
		{"TrackSearch", func() error { return svc.TrackSearch(ctx, "q", 1) }},
		{"SearchAnalytics", func() error { _, e := svc.SearchAnalytics(ctx); return e }},
		{"PopularSearches", func() error { _, e := svc.PopularSearches(ctx, 5); return e }},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
		})
	}
}
