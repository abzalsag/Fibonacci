package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestCatalogRepositoryIntegration_CategoriesAndStores(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	repo := NewCatalogRepository(pool)
	ctx := context.Background()

	categories, err := repo.ListCategories(ctx)
	if err != nil {
		t.Fatalf("list categories: %v", err)
	}
	if len(categories) < 8 {
		t.Fatalf("expected at least 8 seeded categories, got %d", len(categories))
	}

	stores, err := repo.ListStores(ctx)
	if err != nil {
		t.Fatalf("list stores: %v", err)
	}
	if len(stores) < 4 {
		t.Fatalf("expected at least 4 seeded stores, got %d", len(stores))
	}
	for _, store := range stores {
		if !store.IsActive {
			t.Errorf("inactive store returned: %s", store.Name)
		}
	}
}

func TestCatalogRepositoryIntegration_ProductsSearchAndOffers(t *testing.T) {
	pool := newUsersIntegrationPool(t)
	repo := NewCatalogRepository(pool)
	ctx := context.Background()

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	title := "Integration Smartphone " + suffix
	storeSlug1 := "integration-store-a-" + suffix
	storeSlug2 := "integration-store-b-" + suffix

	var categoryID string
	err := pool.QueryRow(ctx,
		"SELECT id::text FROM categories WHERE slug = 'electronics' LIMIT 1",
	).Scan(&categoryID)
	if err != nil {
		t.Fatalf("find seeded electronics category: %v", err)
	}

	var productID string
	err = pool.QueryRow(ctx, `
		INSERT INTO products (category_id, title, brand, model, description, attributes)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb)
		RETURNING id::text
	`, categoryID, title, "IntegrationBrand", "Model-"+suffix,
		"Integration test product", `{"memory":"256GB"}`,
	).Scan(&productID)
	if err != nil {
		t.Fatalf("insert product: %v", err)
	}

	var storeA, storeB string
	err = pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug) VALUES ($1, $2)
		RETURNING id::text
	`, "Integration Store A", storeSlug1).Scan(&storeA)
	if err != nil {
		t.Fatalf("insert store A: %v", err)
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug) VALUES ($1, $2)
		RETURNING id::text
	`, "Integration Store B", storeSlug2).Scan(&storeB)
	if err != nil {
		t.Fatalf("insert store B: %v", err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DELETE FROM products WHERE id = $1", productID)
		_, _ = pool.Exec(context.Background(), "DELETE FROM stores WHERE id IN ($1, $2)", storeA, storeB)
	})

	product, err := repo.GetProductByID(ctx, productID)
	if err != nil {
		t.Fatalf("get product by ID: %v", err)
	}
	if product == nil {
		t.Fatal("expected product, got nil")
	}
	if product.Title != title {
		t.Errorf("title = %q, want %q", product.Title, title)
	}

	missing, err := repo.GetProductByID(ctx, "00000000-0000-0000-0000-000000000000")
	if err != nil {
		t.Fatalf("get missing product: %v", err)
	}
	if missing != nil {
		t.Fatal("expected nil for missing product")
	}

	products, err := repo.ListProducts(ctx, 100, 0)
	if err != nil {
		t.Fatalf("list products: %v", err)
	}
	found := false
	for _, item := range products {
		if item.ID == productID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("inserted product not found in product list")
	}

	searchResults, err := repo.SearchProducts(ctx, title, 20, 0)
	if err != nil {
		t.Fatalf("search products: %v", err)
	}
	found = false
	for _, item := range searchResults {
		if item.ID == productID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("inserted product not found in full-text search")
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO offers (product_id, store_id, price, currency, product_url, availability)
		VALUES
			($1, $2, 250000, 'KZT', 'https://example.test/a', 'in_stock'),
			($1, $3, 220000, 'KZT', 'https://example.test/b', 'in_stock')
	`, productID, storeA, storeB)
	if err != nil {
		t.Fatalf("insert offers: %v", err)
	}

	offers, err := repo.ListOffersByProduct(ctx, productID)
	if err != nil {
		t.Fatalf("list offers: %v", err)
	}
	if len(offers) != 2 {
		t.Fatalf("expected 2 offers, got %d", len(offers))
	}
	if offers[0].Price > offers[1].Price {
		t.Errorf("offers are not sorted by ascending price: %v then %v",
			offers[0].Price, offers[1].Price)
	}
	if offers[0].StoreName != "Integration Store B" {
		t.Errorf("cheapest offer store = %q, want Integration Store B", offers[0].StoreName)
	}
}
