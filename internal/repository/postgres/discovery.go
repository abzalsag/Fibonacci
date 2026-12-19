package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DiscoveryRepository struct {
	db *pgxpool.Pool
}

func NewDiscoveryRepository(db *pgxpool.Pool) *DiscoveryRepository {
	return &DiscoveryRepository{db: db}
}

type TrendingProduct struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Brand      string  `json:"brand"`
	ImageURL   string  `json:"image_url"`
	Category   string  `json:"category"`
	MinPrice   float64 `json:"min_price"`
	OfferCount int     `json:"offer_count"`
}

type PopularCategory struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	ProductCount int    `json:"product_count"`
}

type SearchSuggestion struct {
	Value string `json:"value"`
	Type  string `json:"type"`
}

type PriceDrop struct {
	ProductID    string  `json:"product_id"`
	Title        string  `json:"title"`
	ImageURL     string  `json:"image_url"`
	CurrentPrice float64 `json:"current_price"`
	AveragePrice float64 `json:"average_price"`
	DropPercent  float64 `json:"drop_percent"`
}

func (r *DiscoveryRepository) Trending(ctx context.Context, limit int) ([]TrendingProduct, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.id::text, p.title, COALESCE(p.brand, ''),
		       COALESCE(p.image_url, ''), COALESCE(c.name, ''),
		       COALESCE(MIN(o.price), 0)::float8,
		       COUNT(o.id)::int
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN catalog_offers o ON o.product_id = p.id
		GROUP BY p.id, c.name
		ORDER BY COUNT(o.id) DESC, p.created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]TrendingProduct, 0)
	for rows.Next() {
		var item TrendingProduct
		if err := rows.Scan(
			&item.ID, &item.Title, &item.Brand, &item.ImageURL,
			&item.Category, &item.MinPrice, &item.OfferCount,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *DiscoveryRepository) PopularCategories(ctx context.Context, limit int) ([]PopularCategory, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id::text, c.name, c.slug,
		       COUNT(DISTINCT p.id)::int
		FROM categories c
		LEFT JOIN products p ON p.category_id = c.id
		GROUP BY c.id
		ORDER BY COUNT(DISTINCT p.id) DESC, c.name ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PopularCategory, 0)
	for rows.Next() {
		var item PopularCategory
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.ProductCount); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *DiscoveryRepository) Suggestions(ctx context.Context, query string, limit int) ([]SearchSuggestion, error) {
	rows, err := r.db.Query(ctx, `
		SELECT value, kind
		FROM (
			SELECT DISTINCT p.title AS value, 'product' AS kind
			FROM products p
			WHERE p.title ILIKE $1 OR COALESCE(p.brand, '') ILIKE $1
			UNION
			SELECT DISTINCT c.name AS value, 'category' AS kind
			FROM categories c
			WHERE c.name ILIKE $1
		) suggestions
		ORDER BY value
		LIMIT $2
	`, "%"+query+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]SearchSuggestion, 0)
	for rows.Next() {
		var item SearchSuggestion
		if err := rows.Scan(&item.Value, &item.Type); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *DiscoveryRepository) PriceDrops(ctx context.Context, limit int) ([]PriceDrop, error) {
	rows, err := r.db.Query(ctx, `
		WITH historical AS (
			SELECT offer_id, AVG(price) AS average_price
			FROM price_history
			WHERE recorded_at >= NOW() - INTERVAL '30 days'
			GROUP BY offer_id
		),
		current_offers AS (
			SELECT DISTINCT ON (o.product_id)
			       o.product_id, o.price
			FROM catalog_offers o
			ORDER BY o.product_id, o.price ASC
		),
		product_history AS (
			SELECT co.product_id, co.price AS current_price,
			       AVG(h.average_price) AS average_price
			FROM current_offers co
			JOIN catalog_offers o ON o.product_id = co.product_id
			JOIN historical h ON h.offer_id = o.id
			GROUP BY co.product_id, co.price
		)
		SELECT p.id::text, p.title, COALESCE(p.image_url, ''),
		       ph.current_price::float8,
		       ph.average_price::float8,
		       ((ph.average_price - ph.current_price) / NULLIF(ph.average_price, 0) * 100)::float8
		FROM product_history ph
		JOIN products p ON p.id = ph.product_id
		WHERE ph.average_price > ph.current_price
		ORDER BY (ph.average_price - ph.current_price) / NULLIF(ph.average_price, 0) DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PriceDrop, 0)
	for rows.Next() {
		var item PriceDrop
		if err := rows.Scan(
			&item.ProductID, &item.Title, &item.ImageURL,
			&item.CurrentPrice, &item.AveragePrice, &item.DropPercent,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
