package service

import (
	"context"
	"errors"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type catalogTestRepository struct {
	categories []postgres.Category
	stores     []postgres.Store
	products   []postgres.Product
	product    *postgres.Product
	offers     []postgres.Offer
	err        error

	lastQuery  string
	lastLimit  int
	lastOffset int
	lastID     string
	searchUsed bool
}

func (r *catalogTestRepository) ListCategories(context.Context) ([]postgres.Category, error) {
	return r.categories, r.err
}

func (r *catalogTestRepository) ListStores(context.Context) ([]postgres.Store, error) {
	return r.stores, r.err
}

func (r *catalogTestRepository) ListProducts(_ context.Context, limit, offset int) ([]postgres.Product, error) {
	r.lastLimit, r.lastOffset = limit, offset
	r.searchUsed = false
	return r.products, r.err
}

func (r *catalogTestRepository) SearchProducts(_ context.Context, query string, limit, offset int) ([]postgres.Product, error) {
	r.lastQuery = query
	r.lastLimit, r.lastOffset = limit, offset
	r.searchUsed = true
	return r.products, r.err
}

func (r *catalogTestRepository) GetProductByID(_ context.Context, id string) (*postgres.Product, error) {
	r.lastID = id
	return r.product, r.err
}

func (r *catalogTestRepository) ListOffersByProduct(_ context.Context, id string) ([]postgres.Offer, error) {
	r.lastID = id
	return r.offers, r.err
}

func TestCatalogServiceCategories(t *testing.T) {
	expected := []postgres.Category{{ID: "cat-1", Name: "Electronics"}}
	repo := &catalogTestRepository{categories: expected}
	got, err := NewCatalogService(repo).Categories(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "cat-1" {
		t.Fatalf("unexpected categories: %+v", got)
	}
}

func TestCatalogServiceStores(t *testing.T) {
	expected := []postgres.Store{{ID: "store-1", Name: "Kaspi"}}
	repo := &catalogTestRepository{stores: expected}
	got, err := NewCatalogService(repo).Stores(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Name != "Kaspi" {
		t.Fatalf("unexpected stores: %+v", got)
	}
}

func TestCatalogServiceProducts(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantSearch bool
	}{
		{name: "list products"},
		{name: "search products", query: "iPhone", wantSearch: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &catalogTestRepository{
				products: []postgres.Product{{ID: "p-1", Title: "iPhone"}},
			}
			_, err := NewCatalogService(repo).Products(context.Background(), tt.query, 10, 5)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.searchUsed != tt.wantSearch {
				t.Fatalf("searchUsed = %v, want %v", repo.searchUsed, tt.wantSearch)
			}
			if repo.lastLimit != 10 || repo.lastOffset != 5 {
				t.Fatalf("pagination = %d/%d, want 10/5", repo.lastLimit, repo.lastOffset)
			}
			if tt.wantSearch && repo.lastQuery != tt.query {
				t.Fatalf("query = %q, want %q", repo.lastQuery, tt.query)
			}
		})
	}
}

func TestCatalogServiceProduct(t *testing.T) {
	expected := &postgres.Product{ID: "p-1", Title: "Laptop"}
	repo := &catalogTestRepository{product: expected}

	got, err := NewCatalogService(repo).Product(context.Background(), "p-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || got.ID != expected.ID {
		t.Fatalf("unexpected product: %+v", got)
	}
	if repo.lastID != "p-1" {
		t.Fatalf("repository received ID %q", repo.lastID)
	}
}

func TestCatalogServiceOffers(t *testing.T) {
	expected := []postgres.Offer{
		{ID: "o-1", Price: 100000},
		{ID: "o-2", Price: 120000},
	}
	repo := &catalogTestRepository{offers: expected}

	got, err := NewCatalogService(repo).Offers(context.Background(), "p-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].ID != "o-1" {
		t.Fatalf("unexpected offers: %+v", got)
	}
	if repo.lastID != "p-1" {
		t.Fatalf("repository received ID %q", repo.lastID)
	}
}

func TestCatalogServicePropagatesErrors(t *testing.T) {
	expectedErr := errors.New("database unavailable")
	repo := &catalogTestRepository{err: expectedErr}
	svc := NewCatalogService(repo)

	_, err := svc.Categories(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("error = %v, want %v", err, expectedErr)
	}
}
