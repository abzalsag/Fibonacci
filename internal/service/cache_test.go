package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

var errCacheMiss = errors.New("cache miss")

type memoryCache struct {
	mu        sync.Mutex
	data      map[string][]byte
	getErr    error
	setErr    error
	deleteErr error
}

func newMemoryCache() *memoryCache {
	return &memoryCache{data: make(map[string][]byte)}
}

func (m *memoryCache) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.getErr != nil {
		return nil, m.getErr
	}
	value, ok := m.data[key]
	if !ok {
		return nil, errCacheMiss
	}
	return append([]byte(nil), value...), nil
}

func (m *memoryCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.setErr != nil {
		return m.setErr
	}
	m.data[key] = append([]byte(nil), value...)
	return nil
}

func (m *memoryCache) DeletePrefix(_ context.Context, prefix string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.deleteErr != nil {
		return m.deleteErr
	}
	for key := range m.data {
		if strings.HasPrefix(key, prefix) {
			delete(m.data, key)
		}
	}
	return nil
}

type cacheCatalogRepo struct {
	categoriesCalls int
	categories      []postgres.Category
}

func (r *cacheCatalogRepo) ListCategories(context.Context) ([]postgres.Category, error) {
	r.categoriesCalls++
	return r.categories, nil
}

func (r *cacheCatalogRepo) ListStores(context.Context) ([]postgres.Store, error) {
	return nil, nil
}

func (r *cacheCatalogRepo) ListProducts(context.Context, int, int) ([]postgres.Product, error) {
	return nil, nil
}

func (r *cacheCatalogRepo) SearchProducts(context.Context, string, int, int) ([]postgres.Product, error) {
	return nil, nil
}

func (r *cacheCatalogRepo) GetProductByID(context.Context, string) (*postgres.Product, error) {
	return nil, nil
}

func (r *cacheCatalogRepo) ListOffersByProduct(context.Context, string) ([]postgres.Offer, error) {
	return nil, nil
}

type cacheSearchRepo struct {
	calls   int
	results []postgres.SearchResult
}

func (r *cacheSearchRepo) Search(_ context.Context, _ postgres.SearchFilters) ([]postgres.SearchResult, error) {
	r.calls++
	return r.results, nil
}

func TestCatalogServiceUsesCache(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	repo := &cacheCatalogRepo{
		categories: []postgres.Category{{Name: "Electronics"}},
	}
	svc := NewCatalogService(repo, cache)

	first, err := svc.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if repo.categoriesCalls != 1 {
		t.Fatalf("expected 1 repository call, got %d", repo.categoriesCalls)
	}
	if len(first) != 1 || len(second) != 1 || second[0].Name != "Electronics" {
		t.Fatalf("unexpected cached categories: first=%v second=%v", first, second)
	}
}

func TestCatalogServiceFallsBackWhenCacheFails(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	cache.getErr = errors.New("redis unavailable")
	cache.setErr = errors.New("redis write failed")

	repo := &cacheCatalogRepo{
		categories: []postgres.Category{{Name: "Books"}},
	}
	svc := NewCatalogService(repo, cache)

	result, err := svc.Categories(ctx)
	if err != nil {
		t.Fatalf("expected repository fallback, got error: %v", err)
	}
	if len(result) != 1 || result[0].Name != "Books" {
		t.Fatalf("unexpected result: %v", result)
	}
	if repo.categoriesCalls != 1 {
		t.Fatalf("expected 1 repository call, got %d", repo.categoriesCalls)
	}
}

func TestCatalogServiceTreatsInvalidJSONAsCacheMiss(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	cache.data["fibonacci:catalog:categories"] = []byte("{invalid")

	repo := &cacheCatalogRepo{
		categories: []postgres.Category{{Name: "Sports"}},
	}
	svc := NewCatalogService(repo, cache)

	result, err := svc.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if repo.categoriesCalls != 1 {
		t.Fatalf("expected repository fallback, got %d calls", repo.categoriesCalls)
	}
	if len(result) != 1 || result[0].Name != "Sports" {
		t.Fatalf("unexpected result: %v", result)
	}
}

func TestCatalogServiceInvalidatesCache(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	repo := &cacheCatalogRepo{
		categories: []postgres.Category{{Name: "Electronics"}},
	}
	svc := NewCatalogService(repo, cache)

	if _, err := svc.Categories(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.data["fibonacci:catalog:categories"]; !ok {
		t.Fatal("expected categories to be cached")
	}

	if err := svc.Invalidate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.data["fibonacci:catalog:categories"]; ok {
		t.Fatal("expected catalog cache to be invalidated")
	}

	if _, err := svc.Categories(ctx); err != nil {
		t.Fatal(err)
	}
	if repo.categoriesCalls != 2 {
		t.Fatalf("expected 2 repository calls after invalidation, got %d", repo.categoriesCalls)
	}
}

func TestSearchServiceUsesCacheAfterNormalization(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	repo := &cacheSearchRepo{
		results: []postgres.SearchResult{{Title: "Laptop"}},
	}
	svc := NewSearchService(repo, cache)

	_, err := svc.Search(ctx, postgres.SearchFilters{Query: "laptop"})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.Search(ctx, postgres.SearchFilters{
		Query:  "laptop",
		Limit:  20,
		Offset: 0,
	})
	if err != nil {
		t.Fatal(err)
	}

	if repo.calls != 1 {
		t.Fatalf("expected 1 repository call, got %d", repo.calls)
	}
}

func TestSearchServiceFallsBackWhenCacheFails(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	cache.getErr = errors.New("redis unavailable")
	cache.setErr = errors.New("redis write failed")

	repo := &cacheSearchRepo{
		results: []postgres.SearchResult{{Title: "Phone"}},
	}
	svc := NewSearchService(repo, cache)

	result, err := svc.Search(ctx, postgres.SearchFilters{Query: "phone"})
	if err != nil {
		t.Fatalf("expected repository fallback, got error: %v", err)
	}
	if repo.calls != 1 || len(result) != 1 {
		t.Fatalf("unexpected fallback result: calls=%d results=%v", repo.calls, result)
	}
}

func TestSearchServiceInvalidatesCache(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	repo := &cacheSearchRepo{
		results: []postgres.SearchResult{{Title: "Phone"}},
	}
	svc := NewSearchService(repo, cache)

	if _, err := svc.Search(ctx, postgres.SearchFilters{Query: "phone"}); err != nil {
		t.Fatal(err)
	}
	if len(cache.data) != 1 {
		t.Fatalf("expected one cached search, got %d", len(cache.data))
	}

	if err := svc.Invalidate(ctx); err != nil {
		t.Fatal(err)
	}
	if len(cache.data) != 0 {
		t.Fatalf("expected empty cache, got %d entries", len(cache.data))
	}
}

func TestCacheInvalidationReturnsRedisError(t *testing.T) {
	ctx := context.Background()
	cache := newMemoryCache()
	cache.deleteErr = errors.New("redis delete failed")

	catalog := NewCatalogService(&cacheCatalogRepo{}, cache)
	search := NewSearchService(&cacheSearchRepo{}, cache)

	if err := catalog.Invalidate(ctx); err == nil {
		t.Fatal("expected catalog invalidation error")
	}
	if err := search.Invalidate(ctx); err == nil {
		t.Fatal("expected search invalidation error")
	}
}
