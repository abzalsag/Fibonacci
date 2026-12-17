package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
	"github.com/abzalsag/fibonacci/internal/service"
)

type catalogHandlerRepository struct {
	categories []postgres.Category
	stores     []postgres.Store
	products   []postgres.Product
	product    *postgres.Product
	offers     []postgres.Offer
	err        error
}

func (r *catalogHandlerRepository) ListCategories(context.Context) ([]postgres.Category, error) {
	return r.categories, r.err
}
func (r *catalogHandlerRepository) ListStores(context.Context) ([]postgres.Store, error) {
	return r.stores, r.err
}
func (r *catalogHandlerRepository) ListProducts(context.Context, int, int) ([]postgres.Product, error) {
	return r.products, r.err
}
func (r *catalogHandlerRepository) SearchProducts(context.Context, string, int, int) ([]postgres.Product, error) {
	return r.products, r.err
}
func (r *catalogHandlerRepository) GetProductByID(context.Context, string) (*postgres.Product, error) {
	return r.product, r.err
}
func (r *catalogHandlerRepository) ListOffersByProduct(context.Context, string) ([]postgres.Offer, error) {
	return r.offers, r.err
}

func newCatalogTestHandler(repo *catalogHandlerRepository) *Handler {
	return NewHandler(service.NewCatalogService(repo))
}

func TestCategoriesHandler(t *testing.T) {
	repo := &catalogHandlerRepository{
		categories: []postgres.Category{{ID: "c-1", Name: "Electronics"}},
	}
	rec := httptest.NewRecorder()
	newCatalogTestHandler(repo).Categories(rec, httptest.NewRequest(http.MethodGet, "/categories", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected content type: %s", rec.Header().Get("Content-Type"))
	}

	var body struct {
		Items []postgres.Category `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 || body.Items[0].Name != "Electronics" {
		t.Fatalf("unexpected response: %+v", body)
	}
}

func TestStoresHandler(t *testing.T) {
	repo := &catalogHandlerRepository{
		stores: []postgres.Store{{ID: "s-1", Name: "Kaspi"}},
	}
	rec := httptest.NewRecorder()
	newCatalogTestHandler(repo).Stores(rec, httptest.NewRequest(http.MethodGet, "/stores", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("invalid JSON: %s", rec.Body.String())
	}
}

func TestProductsHandlerPagination(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantLimit  int
		wantOffset int
	}{
		{name: "defaults", query: "", wantLimit: 20, wantOffset: 0},
		{name: "custom", query: "?limit=50&offset=10", wantLimit: 50, wantOffset: 10},
		{name: "too large limit", query: "?limit=101", wantLimit: 20, wantOffset: 0},
		{name: "negative offset", query: "?limit=10&offset=-1", wantLimit: 10, wantOffset: 0},
		{name: "invalid values", query: "?limit=abc&offset=abc", wantLimit: 20, wantOffset: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &catalogHandlerRepository{products: []postgres.Product{}}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/products"+tt.query, nil)

			newCatalogTestHandler(repo).Products(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
			}

			var body struct {
				Limit  int    `json:"limit"`
				Offset int    `json:"offset"`
				Query  string `json:"query"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Limit != tt.wantLimit || body.Offset != tt.wantOffset {
				t.Fatalf("pagination = %d/%d, want %d/%d",
					body.Limit, body.Offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestProductsHandlerSearchQuery(t *testing.T) {
	repo := &catalogHandlerRepository{products: []postgres.Product{}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/products?q=iPhone", nil)

	newCatalogTestHandler(repo).Products(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["query"] != "iPhone" {
		t.Fatalf("query = %v, want iPhone", body["query"])
	}
}

func TestProductHandler(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		repo := &catalogHandlerRepository{product: &postgres.Product{ID: "p-1", Title: "Laptop"}}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/products/p-1", nil)
		req.SetPathValue("id", "p-1")

		newCatalogTestHandler(repo).Product(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("not found", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/products/missing", nil)
		req.SetPathValue("id", "missing")

		newCatalogTestHandler(&catalogHandlerRepository{}).Product(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
	})
}

func TestOffersHandlerCalculatesSavings(t *testing.T) {
	repo := &catalogHandlerRepository{
		offers: []postgres.Offer{
			{ID: "cheap", Price: 80000, Currency: "KZT"},
			{ID: "expensive", Price: 100000, Currency: "KZT"},
		},
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/products/p-1/offers", nil)
	req.SetPathValue("id", "p-1")

	newCatalogTestHandler(repo).Offers(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}

	var body struct {
		OfferCount     int            `json:"offer_count"`
		Cheapest       postgres.Offer `json:"cheapest_offer"`
		MostExpensive  postgres.Offer `json:"most_expensive_offer"`
		SavingsAmount  float64        `json:"savings_amount"`
		SavingsPercent float64        `json:"savings_percent"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.OfferCount != 2 {
		t.Fatalf("offer_count = %d, want 2", body.OfferCount)
	}
	if body.Cheapest.ID != "cheap" || body.MostExpensive.ID != "expensive" {
		t.Fatalf("incorrect cheapest/most expensive offers: %+v", body)
	}
	if body.SavingsAmount != 20000 || body.SavingsPercent != 20 {
		t.Fatalf("savings = %v / %v, want 20000 / 20", body.SavingsAmount, body.SavingsPercent)
	}
}

func TestOffersHandlerEmpty(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/products/p-1/offers", nil)
	req.SetPathValue("id", "p-1")

	newCatalogTestHandler(&catalogHandlerRepository{}).Offers(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["offer_count"] != float64(0) || body["savings_amount"] != float64(0) {
		t.Fatalf("unexpected empty offers response: %+v", body)
	}
}

func TestCatalogHandlersReturnInternalError(t *testing.T) {
	methods := []struct {
		name string
		call func(*Handler, http.ResponseWriter, *http.Request)
	}{
		{"categories", (*Handler).Categories},
		{"stores", (*Handler).Stores},
		{"products", (*Handler).Products},
		{"product", (*Handler).Product},
		{"offers", (*Handler).Offers},
	}

	for _, tt := range methods {
		t.Run(tt.name, func(t *testing.T) {
			repo := &catalogHandlerRepository{err: errors.New("database error")}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.SetPathValue("id", "p-1")

			tt.call(newCatalogTestHandler(repo), rec, req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProductsHandlerQueryEncoding(t *testing.T) {
	repo := &catalogHandlerRepository{products: []postgres.Product{}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/products?"+url.Values{"q": {"Samsung Galaxy"}}.Encode(), nil)

	newCatalogTestHandler(repo).Products(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
