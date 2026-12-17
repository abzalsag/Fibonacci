package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type storeAnalyticsRepoFake struct {
	items []postgres.StoreAnalytics
	err   error
}

func (f *storeAnalyticsRepoFake) List(context.Context) ([]postgres.StoreAnalytics, error) {
	return f.items, f.err
}

func TestStoreAnalyticsServiceList(t *testing.T) {
	want := []postgres.StoreAnalytics{{StoreName: "Kaspi", OfferCount: 10}}
	svc := NewStoreAnalyticsService(&storeAnalyticsRepoFake{items: want})
	got, err := svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].StoreName != "Kaspi" || got[0].OfferCount != 10 {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestStoreAnalyticsServiceError(t *testing.T) {
	want := errors.New("repository error")
	svc := NewStoreAnalyticsService(&storeAnalyticsRepoFake{err: want})
	_, err := svc.List(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}
