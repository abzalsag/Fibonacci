package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Deal struct {
	ProductID      string  `json:"product_id"`
	Title          string  `json:"title"`
	Brand          string  `json:"brand"`
	ImageURL       string  `json:"image_url"`
	StoreName      string  `json:"store_name"`
	StoreSlug      string  `json:"store_slug"`
	BestPrice      float64 `json:"best_price"`
	AveragePrice   float64 `json:"average_price"`
	HighestPrice   float64 `json:"highest_price"`
	SavingsAmount  float64 `json:"savings_amount"`
	SavingsPercent float64 `json:"savings_percent"`
	OfferCount     int64   `json:"offer_count"`
	ProductURL     string  `json:"product_url"`
}

type DealsRepository struct {
	pool *pgxpool.Pool
}

func NewDealsRepository(pool *pgxpool.Pool) *DealsRepository {
	return &DealsRepository{pool: pool}
}

func (r *DealsRepository) List(ctx context.Context, limit int) ([]Deal, error) {
	rows, err := r.pool.Query(ctx, `
		WITH price_stats AS (
			SELECT
				p.id,
				p.title,
				COALESCE(p.brand, '') AS brand,
				COALESCE(p.image_url, '') AS image_url,
				MIN(o.price) AS best_price,
				AVG(o.price) AS average_price,
				MAX(o.price) AS highest_price,
				COUNT(o.id) AS offer_count
			FROM products p
			JOIN catalog_offers o ON o.product_id = p.id
			WHERE o.availability = 'in_stock'
			GROUP BY p.id, p.title, p.brand, p.image_url
			HAVING COUNT(o.id) >= 2 AND MAX(o.price) > MIN(o.price)
		),
		best_offers AS (
			SELECT DISTINCT ON (o.product_id)
				o.product_id,
				s.name AS store_name,
				s.slug AS store_slug,
				o.product_url
			FROM catalog_offers o
			JOIN stores s ON s.id = o.store_id
			WHERE o.availability = 'in_stock'
			ORDER BY o.product_id, o.price ASC
		)
		SELECT
			ps.id::text,
			ps.title,
			ps.brand,
			ps.image_url,
			bo.store_name,
			bo.store_slug,
			ps.best_price::float8,
			ps.average_price::float8,
			ps.highest_price::float8,
			(ps.average_price - ps.best_price)::float8,
			CASE
				WHEN ps.average_price > 0
				THEN ((ps.average_price - ps.best_price) / ps.average_price * 100)::float8
				ELSE 0
			END,
			ps.offer_count,
			bo.product_url
		FROM price_stats ps
		JOIN best_offers bo ON bo.product_id = ps.id
		ORDER BY savings_percent DESC, savings_amount DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	deals := make([]Deal, 0)
	for rows.Next() {
		var d Deal
		if err := rows.Scan(
			&d.ProductID,
			&d.Title,
			&d.Brand,
			&d.ImageURL,
			&d.StoreName,
			&d.StoreSlug,
			&d.BestPrice,
			&d.AveragePrice,
			&d.HighestPrice,
			&d.SavingsAmount,
			&d.SavingsPercent,
			&d.OfferCount,
			&d.ProductURL,
		); err != nil {
			return nil, err
		}
		deals = append(deals, d)
	}

	return deals, rows.Err()
}
