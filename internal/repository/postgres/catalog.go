package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CatalogRepository struct {
	db *pgxpool.Pool
}

func NewCatalogRepository(db *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{db: db}
}

type Category struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
	Slug     string  `json:"slug"`
}

type Store struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Slug       string  `json:"slug"`
	WebsiteURL *string `json:"website_url"`
	LogoURL    *string `json:"logo_url"`
	IsActive   bool    `json:"is_active"`
}

type Product struct {
	ID          string          `json:"id"`
	CategoryID  *string         `json:"category_id"`
	Title       string          `json:"title"`
	Brand       *string         `json:"brand"`
	Model       *string         `json:"model"`
	Description *string         `json:"description"`
	ImageURL    *string         `json:"image_url"`
	Attributes  json.RawMessage `json:"attributes"`
}

type Offer struct {
	ID           string  `json:"id"`
	ProductID    string  `json:"product_id"`
	StoreID      string  `json:"store_id"`
	StoreName    string  `json:"store_name"`
	Price        float64 `json:"price"`
	Currency     string  `json:"currency"`
	ProductURL   string  `json:"product_url"`
	Availability string  `json:"availability"`
}

func (r *CatalogRepository) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, parent_id, name, slug
		FROM categories
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Category, 0)
	for rows.Next() {
		var item Category
		if err := rows.Scan(
			&item.ID,
			&item.ParentID,
			&item.Name,
			&item.Slug,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *CatalogRepository) ListStores(ctx context.Context) ([]Store, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, slug, website_url, logo_url, is_active
		FROM stores
		WHERE is_active = TRUE
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Store, 0)
	for rows.Next() {
		var item Store
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Slug,
			&item.WebsiteURL,
			&item.LogoURL,
			&item.IsActive,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *CatalogRepository) ListProducts(
	ctx context.Context,
	limit, offset int,
) ([]Product, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, category_id, title, brand, model,
		       description, image_url, attributes
		FROM products
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

func (r *CatalogRepository) SearchProducts(
	ctx context.Context,
	query string,
	limit, offset int,
) ([]Product, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, category_id, title, brand, model,
		       description, image_url, attributes
		FROM products
		WHERE to_tsvector('simple', title)
		      @@ plainto_tsquery('simple', $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanProducts(rows)
}

func (r *CatalogRepository) GetProductByID(
	ctx context.Context,
	id string,
) (*Product, error) {
	var item Product

	err := r.db.QueryRow(ctx, `
		SELECT id, category_id, title, brand, model,
		       description, image_url, attributes
		FROM products
		WHERE id = $1
	`, id).Scan(
		&item.ID,
		&item.CategoryID,
		&item.Title,
		&item.Brand,
		&item.Model,
		&item.Description,
		&item.ImageURL,
		&item.Attributes,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *CatalogRepository) UpdateProductImage(
	ctx context.Context,
	id string,
	imageURL string,
) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE products
		SET image_url = $2, updated_at = NOW()
		WHERE id = $1
	`, id, imageURL)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *CatalogRepository) ListOffersByProduct(
	ctx context.Context,
	productID string,
) ([]Offer, error) {
	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.product_id, o.store_id, s.name,
		       o.price, o.currency, o.product_url, o.availability
		FROM catalog_offers o
		JOIN stores s ON s.id = o.store_id
		WHERE o.product_id = $1
		ORDER BY o.price ASC
	`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Offer, 0)
	for rows.Next() {
		var item Offer
		if err := rows.Scan(
			&item.ID,
			&item.ProductID,
			&item.StoreID,
			&item.StoreName,
			&item.Price,
			&item.Currency,
			&item.ProductURL,
			&item.Availability,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func scanProducts(rows pgx.Rows) ([]Product, error) {
	items := make([]Product, 0)

	for rows.Next() {
		var item Product
		if err := rows.Scan(
			&item.ID,
			&item.CategoryID,
			&item.Title,
			&item.Brand,
			&item.Model,
			&item.Description,
			&item.ImageURL,
			&item.Attributes,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
