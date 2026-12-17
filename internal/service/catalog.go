package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type CatalogRepository interface {
	ListCategories(context.Context) ([]postgres.Category, error)
	ListStores(context.Context) ([]postgres.Store, error)
	ListProducts(context.Context, int, int) ([]postgres.Product, error)
	SearchProducts(context.Context, string, int, int) ([]postgres.Product, error)
	GetProductByID(context.Context, string) (*postgres.Product, error)
	ListOffersByProduct(context.Context, string) ([]postgres.Offer, error)
}

type CatalogService struct {
	repo CatalogRepository
}

func NewCatalogService(repo CatalogRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) Categories(ctx context.Context) ([]postgres.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *CatalogService) Stores(ctx context.Context) ([]postgres.Store, error) {
	return s.repo.ListStores(ctx)
}

func (s *CatalogService) Products(ctx context.Context, query string, limit, offset int) ([]postgres.Product, error) {
	if query != "" {
		return s.repo.SearchProducts(ctx, query, limit, offset)
	}
	return s.repo.ListProducts(ctx, limit, offset)
}

func (s *CatalogService) Product(ctx context.Context, id string) (*postgres.Product, error) {
	return s.repo.GetProductByID(ctx, id)
}

func (s *CatalogService) Offers(ctx context.Context, id string) ([]postgres.Offer, error) {
	return s.repo.ListOffersByProduct(ctx, id)
}
