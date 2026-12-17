package service

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

const catalogCacheTTL = 60 * time.Second
const offersCacheTTL = 30 * time.Second

type CatalogRepository interface {
	ListCategories(context.Context) ([]postgres.Category, error)
	ListStores(context.Context) ([]postgres.Store, error)
	ListProducts(context.Context, int, int) ([]postgres.Product, error)
	SearchProducts(context.Context, string, int, int) ([]postgres.Product, error)
	GetProductByID(context.Context, string) (*postgres.Product, error)
	ListOffersByProduct(context.Context, string) ([]postgres.Offer, error)
}

type CatalogService struct {
	repo  CatalogRepository
	cache Cache
}

func NewCatalogService(repo CatalogRepository, caches ...Cache) *CatalogService {
	s := &CatalogService{repo: repo}
	if len(caches) > 0 {
		s.cache = caches[0]
	}
	return s
}

func (s *CatalogService) Categories(ctx context.Context) ([]postgres.Category, error) {
	const key = "fibonacci:catalog:categories"

	if value, ok := cacheRead[[]postgres.Category](ctx, s.cache, key); ok {
		return value, nil
	}

	value, err := s.repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}

	cacheWrite(ctx, s.cache, key, value, catalogCacheTTL)
	return value, nil
}

func (s *CatalogService) Stores(ctx context.Context) ([]postgres.Store, error) {
	const key = "fibonacci:catalog:stores"

	if value, ok := cacheRead[[]postgres.Store](ctx, s.cache, key); ok {
		return value, nil
	}

	value, err := s.repo.ListStores(ctx)
	if err != nil {
		return nil, err
	}

	cacheWrite(ctx, s.cache, key, value, catalogCacheTTL)
	return value, nil
}

func (s *CatalogService) Products(ctx context.Context, query string, limit, offset int) ([]postgres.Product, error) {
	key := fmt.Sprintf(
		"fibonacci:catalog:products:%s:%d:%d",
		url.QueryEscape(query), limit, offset,
	)

	if value, ok := cacheRead[[]postgres.Product](ctx, s.cache, key); ok {
		return value, nil
	}

	var (
		value []postgres.Product
		err   error
	)

	if query != "" {
		value, err = s.repo.SearchProducts(ctx, query, limit, offset)
	} else {
		value, err = s.repo.ListProducts(ctx, limit, offset)
	}
	if err != nil {
		return nil, err
	}

	cacheWrite(ctx, s.cache, key, value, catalogCacheTTL)
	return value, nil
}

func (s *CatalogService) Product(ctx context.Context, id string) (*postgres.Product, error) {
	key := "fibonacci:catalog:product:" + id

	if value, ok := cacheRead[*postgres.Product](ctx, s.cache, key); ok && value != nil {
		return value, nil
	}

	value, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if value != nil {
		cacheWrite(ctx, s.cache, key, value, catalogCacheTTL)
	}
	return value, nil
}

func (s *CatalogService) Offers(ctx context.Context, id string) ([]postgres.Offer, error) {
	key := "fibonacci:catalog:offers:" + id

	if value, ok := cacheRead[[]postgres.Offer](ctx, s.cache, key); ok {
		return value, nil
	}

	value, err := s.repo.ListOffersByProduct(ctx, id)
	if err != nil {
		return nil, err
	}

	cacheWrite(ctx, s.cache, key, value, offersCacheTTL)
	return value, nil
}

func (s *CatalogService) Invalidate(ctx context.Context) error {
	if s.cache == nil {
		return nil
	}
	return s.cache.DeletePrefix(ctx, "fibonacci:catalog:")
}

func (s *CatalogService) InvalidateProduct(ctx context.Context, id string) error {
	if s.cache == nil {
		return nil
	}
	if err := s.cache.DeletePrefix(ctx, "fibonacci:catalog:product:"+id); err != nil {
		return err
	}
	return s.cache.DeletePrefix(ctx, "fibonacci:catalog:offers:"+id)
}
