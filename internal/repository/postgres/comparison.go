package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductComparison struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Brand         string  `json:"brand"`
	CategoryID    string  `json:"category_id"`
	LowestPrice   float64 `json:"lowest_price"`
	HighestPrice  float64 `json:"highest_price"`
	AveragePrice  float64 `json:"average_price"`
	OfferCount    int     `json:"offer_count"`
	StoreCount    int     `json:"store_count"`
	CheapestStore string  `json:"cheapest_store"`
}

type ComparisonRepository struct {
	pool *pgxpool.Pool
}

func NewComparisonRepository(pool *pgxpool.Pool) *ComparisonRepository {
	return &ComparisonRepository{pool: pool}
}

func (r *ComparisonRepository) Compare(
	ctx context.Context,
	ids []string,
) ([]ProductComparison, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			p.id::text,
			p.title,
			COALESCE(p.brand, ''),
			p.category_id::text,
			COALESCE(MIN(o.price), 0)::float8,
			COALESCE(MAX(o.price), 0)::float8,
			COALESCE(AVG(o.price), 0)::float8,
			COUNT(o.id)::int,
			COUNT(DISTINCT o.store_id)::int,
			COALESCE(
				(SELECT s.name
				 FROM catalog_offers cheapest
				 JOIN stores s ON s.id = cheapest.store_id
				 WHERE cheapest.product_id = p.id
				 ORDER BY cheapest.price ASC
				 LIMIT 1),
				''
			)
		FROM products p
		LEFT JOIN catalog_offers o ON o.product_id = p.id
		WHERE p.id = ANY($1::uuid[])
		GROUP BY p.id
		ORDER BY MIN(o.price) ASC NULLS LAST
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ProductComparison, 0)

	for rows.Next() {
		var item ProductComparison
		if err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Brand,
			&item.CategoryID,
			&item.LowestPrice,
			&item.HighestPrice,
			&item.AveragePrice,
			&item.OfferCount,
			&item.StoreCount,
			&item.CheapestStore,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
